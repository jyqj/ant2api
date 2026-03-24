# 风控信号与封号根因分析

## 1. 确认不存在的风控（鼠标轨迹）

**Antigravity 不采集用户在编辑器中的鼠标轨迹。**

### 证据

- Go LS 未链接 `AppKit` / `ApplicationServices` / `IOKit` / `Quartz` 这类宿主输入/图形事件框架，也未导入 `NSEvent` / `CGEvent` / `AXUIElement` / `IOHID` 等本机输入采集符号。
- `mouse` / `keyboard` / `device` 相关命中稳定落在 Playwright、CDP、Cortex browser automation 与 browser proto 命名空间，不落在宿主机 HID 采集链。
- `CoreServices/FSEvents` 相关符号属于文件 watcher / 索引链，不构成鼠标或硬件风控采集证据。
- 浏览器与终端上下文确实存在，但属于上下文快照：
  - `ContextModuleResult.running_terminal_commands`
  - `ContextModuleResult.browser_state_snapshot`
  - `SerializablePageState.agent_mouse_position`
  它们描述的是代理浏览器页内坐标与终端命令状态，不是宿主机鼠标轨迹。
- completion cache / 上下文刷新主链只命中代码、文档、错误处理与上下文快照逻辑，没有引出 `IOHID` / `CGEvent` / `NSEvent` 这类宿主输入采集。
### 早期文档中关于鼠标追踪的内容（已作废）

`reverse-engineering-antigravity.md` 中第 7 节（"鼠标/浏览器交互追踪体系"）的大部分内容描述的是 **Cortex Agent 浏览器自动化能力**，不是风控鼠标追踪。该部分中 `AgentMousePosition`、`SerializablePageState`、`CortexStep` 等都是 Agent 控制浏览器时的操作记录，与用户风控无关。

---

## 2. 完整风控信号表

> 说明：下表同时保留 **当前 1.20.5 live 已观察到的信号** 与 **静态/历史候选**。凡 `2026-03-12` live 样本未出现的 `X-Goog-*` / `x-cloudaicompanion-trace-id` / `user_defined_cloudaicompanion_project`，不再写成当前核心链必发项。

| 信号 | 说明 | 缺失后果 | 来源 |
|------|------|---------|------|
| `device_fingerprint` | 持久化安装实例 ID（UUID v4，=`installationId`），不是硬件/鼠标指纹 | **致命**：`hasFingerprintSet` 检查失败 | extension.js + 二进制 struct tag |
| `ide_type = 9` | ANTIGRAVITY 硬编码 | **致命**：被识别为异常客户端 | buildClientMetadata() |
| OAuth token + Client ID | `884354919052-...` | **致命**：认证失败 | GetOAuthToken() |
| `User-Agent` HTTP 头 | **按层区分**：启动层带 `antigravity/... google-api-nodejs-client/...`；Go LS 核心层为 `antigravity/<metadata_version> darwin/arm64` | **致命**：非官方 UA 被拒 | extension.js + `codeassistclient.setHeaders()` |
| `X-Goog-Api-Client` | 启动层 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo` 使用 `gl-node/22.21.1`；核心/控制面当前不应硬编码猜测值 | **高**：启动层缺失或核心/控制面伪造旧猜测值都可能暴露异常 | 启动层抓包 / 通用库字符串 |
| `X-Goog-User-Project` | 静态/旧路径候选；2026-03-12 live 核心/控制面未见 | **候选**：当前证据不足以列为必发缺失 | AuthProvider vtable +0x48 |
| `user_agent` (proto field 6) | GenerateContentRequest 内嵌 UA | **高**：三层 UA 交叉验证 | GetUserAgent() |
| `platform` | 1-5 按 OS+Arch | **高**：与来源不匹配 | buildClientMetadata() |
| `ClientMetadata` 一致性 | ide_version 与真实版本匹配 | **高** | setHeaders() |
| `loadCodeAssist` 初始化 | 启动时第一个请求 | **高**：缺少正常启动流程 | fetchLoadCodeAssistResponse() |
| `x-cloudaicompanion-trace-id` | 静态/错误路径信号；2026-03-12 live 样本未见 | **候选**：不能再作为当前主链必发头 | language_server |
| `cloudaicompanion_project` | CAIC 项目标识（proto field 1） | **高**：后端关联项目和用户 | GetCAICProject() |
| **代理检测** | `httpproxy` 包检测代理环境 | **高**：共享代理 IP 关联多账号 | createBaseHTTPClient() |
| **Sentry 错误上报** | 动态采样率，按 RPC/错误模式 | **高**：异常错误模式暴露 2API | ExperimentSentryPayload |
| **`user_defined_cloudaicompanion_project`** | 当前 live 仅在 `loadCodeAssist.allowedTiers[*]` 中出现；未见于 `streamGenerateContent`/`recordCodeAssistMetrics` 请求侧 | **候选**：保留为 schema/业务语义，不再当作当前必发请求字段 | loadCodeAssist 响应 / 静态 schema |
| `request_id` | 每个请求的唯一 ID（当前主路径已收口到两段 `<normalized(string)>/<uuid>`、高置信度四段 `<normalized(string)>/<epoch_ms>/<string>/<int32>` 与独立的 `image_gen/...`） | **中**：缺失导致请求关联异常 | 各请求消息 |
| `trace_id` | 分布式追踪 ID（12+ 消息类型中出现） | **中**：用于跨服务关联 | InlineCompletion*/Conversation*/Completion* |
| `user_acceptance_rate` | 0.25-0.65 为正常 | **中**：行为异常 | UserContext |
| `recent_changes` 时间间隔 | 自然分布 | **中**：机器人检测 | UserContext |
| `RecordCodeAssistMetrics` | 补全反馈上报（顶层 `metrics[]`，事件位于 `CodeAssistMetric.event` oneof） | **中**：有 API 调用无反馈 | recordCodeAssistMetrics() |
| `RecordClientEvent` | 事件上报（含 project + ide_type） | **中**：静默客户端 | POST :recordClientEvent |
| `metric_metadata` | map<string,string> (field 10, JSON="md") | **中**：缺失导致统计断裂 | CodeAssistMetric |
| `ideVersion` 时效性 | 与最新版本匹配 | **中** | Metadata |
| `user_tier_id` | 用户层级（field 22/29），loadCodeAssist 返回 | **中**：缺失导致权限异常 | updateMetadata() |

| `FetchAdminControls` 合规 | 必须调用并遵守 13 个策略开关 | **高**：策略不合规被标记 | fetchAdminControls() |
| `GetUserStatus` + `PlanInfo` | 本地/内部聚合 RPC 能力；**不在当前 live `loadCodeAssist`/`fetchUserInfo` 上游响应中出现** | **中**：仅在需要复刻本地聚合能力时 relevant | GetUserStatus() |
| `LoadCodeAssistResponse` 完整性 | tiers + project + release_channel | **高**：初始化不完整 | fetchLoadCodeAssistResponse() |
| `FetchUserInfoResponse` | user_tags + region_code | **中**：用户上下文缺失 | fetchUserInfo() |
| Token 变更同步 | token 刷新触发 5 缓存全刷新 | **中**：状态不一致 | onTokenChanged() |
| `cascade_id` | 11+ 消息类型, field 1-7, BidiStream/ClientStream | **中**：Agent 操作追踪失败 | 多个 RPC 端点 |
| `conversation_id` | `antigravity.google/conversation_id`（⚠️ 仅确认该 internal key 存在；**不在外部 `GenerateContentRequest`/`StreamGenerateContent` 请求体中出现**） | **低**：仅影响内部对话追踪 | 请求上下文 |
| `CheckUrlDenylist` | URL 黑名单 + `user_denylist` | **中**：绕过 URL 限制被检测 | checkUrlDenylist() |
| Unleash 功能开关 | `ShouldEnableUnleash` + `UnleashContext` | **中**：功能状态不一致 | ShouldEnableUnleash() |
| **`UploadErrorTraces`** | 错误堆栈上传到 API Server | **中**：异常堆栈暴露客户端 | ApiServerService |
| **`RecordProfilingData`** | 性能分析数据上报 | **中**：异常性能特征 | ApiServerService |
| **`rateLimitExceeded`** | Google API 429 速率限制 | **中**：过频触发限流 | Google API |
| **`session_id` FNV-1a 哈希** | 非随机 UUID，FNV-1a 64-bit 十进制字符串 | **高**：模式不匹配被检测 | getSessionID() |
| **`caller_ip` + `caller_supplied_user_agent`** | Google 审计 RequestMetadata | **高**：三层 UA 交叉 + IP 关联 | Google 审计日志 |
| **`ThinkingConfig`** | thinking_budget/supports_thinking | **中**：格式错误触发异常 | GenerationConfig |
| **29 种 ProductEventType + workbench analytics** | 扩展侧 29 种 `ProductEventType` 与宿主 `sendAnalyticsAction` 共同组成前端产品事件面；显式 payload 当前稳定命中 `source/reason/recentFolder*/workspace_*/plugin_id/extensionIds/page/carouselStep/settingId/artifact_*` | **中**：事件缺失、频率异常、payload 模式异常 | ProductAnalyticsLogger |
| 请求频率 | 缓存 TTL 5 分钟 | **低**：过频触发限流 | NewCodeAssistClient() |
| `X-Goog-Request-Reason` | 请求原因说明 | **低**：审计追踪 | AuthProvider vtable +0x48 |

### 2.1 请求体里可见的 Metadata 关联字段

从 `exa.codeium_common_pb.Metadata` 的字符串定义可直接补齐：除前文已确认的 `hardware` / `session_id` / `device_fingerprint` / `user_tier_id` 外，请求体里还显式出现 `user_agent`、`request_id`、`source_address`、`ip_address`、`antigravity_version`、`auth_source`、`user_id`、`url`、`plan_name`、`ide_type`、`force_team_id`、`user_jwt`。这说明风控不是只看 HTTP 头；请求 protobuf 自身也承载了一组可做账号/设备/环境关联的字段。

另外，`has_fingerprint_set` 当前更像 `UserStatus` 响应字段，用于反映服务端是否认定 fingerprint 已设置，而不是客户端单独上送的布尔开关。

### 2.2 上下文链路的审计请求体（与 prompt cache 分开）

从 `api_server.proto` / `analytics.proto` / `context_module.proto` / `codeium_common.proto` 直接补齐：

- `RecordContextRefreshRequest = { metadata=1, refresh_reason=2, did_refresh=3, current_document_absolute_path=4, current_document_relative_path=5, current_document_workspace=6, current_chat_message_id=7, current_document_language=8, latency_ms=9, state_update_latency_ms=10, code_context_counts=11, timestamp=12, local_codebase_queries=13, context_module_stats_json=14, refresh_error=15 }`
- `RecordPinnedContextRequest = { metadata=1, scope=2, previous_scope=3 }`
- `RecordContextToPromptRequest = { metadata=1, prompt_user=2, chat_message_id=3, retrieved_code_context_item_metadata=4, latency_ms=5, timestamp=6, cortex_state=7, prompt_id=8 }`
- `RecordChatRequest` 里还显式出现 `cortex_trajectory_reference = 14`、`pinned_context = 15`，说明聊天审计并不只看文本本身，也会带当前 trajectory / pinned context 视角
- `RetrievedCodeContextItemMetadata = { context_sources=1, context_type=2, scorer=3, score=4, provider_metadata=5, is_in_pinned_scope=6 }`，`ContextScope.items = 1`，而 `ContextScopeItem` 当前已见 `file/directory/repository/code_context/repository_path/file_line_range/text_block/console_log/dom_element/browser_page/browser_code_block/browser_text/conversation/terminal/...` 多种来源
- `ContextRefreshReason = {0=UNSPECIFIED,1=AUTOCOMPLETE,2=CHAT,4=IDE_ACTION,5=CHAT_COMPLETION}`，`ContextUseCase` 至少含 `AUTOCOMPLETE/CHAT/CHAT_COMPLETION/CORTEX_RESEARCH/EVAL/CHAT_COMPLETION_GENERATE/SUPERCOMPLETE/FAST_APPLY/COMMAND_TERMINAL`，`CodeContextSource.7 = PINNED_CONTEXT`

**风控意义：** 服务端不仅能看到“有没有做上下文刷新”，还能看到刷新原因、是否真的刷新、当前文档/语言、局部代码库查询、哪些上下文来源最终进了 prompt、以及这些上下文是否来自 pinned scope。这里是一套**上下文模块审计**请求体，不要和 prompt cache 的 `PromptCacheOptions / ChatStartMetadata` 混写。

又把 request 对象布局也钉实了一层：`RecordContextRefreshRequest.code_context_counts` 是 `+0x70` 的独立槽位，`local_codebase_queries` 是 `+0x80..+0x98` 的 slice，`context_module_stats_json` 在 `+0x98`，`refresh_error` 在 `+0xa8`；`RecordContextToPromptRequest.retrieved_code_context_item_metadata` 是 `+0x28..+0x40` 的 slice，`cortex_state` 在 `+0x50`，`prompt_id` 在 `+0x58`；`RecordPinnedContextRequest.scope/previous_scope` 则稳定在 `+0x10/+0x18`。也就是说，这里不是“顺手打一条布尔审计”，而是一组能把**上下文刷新明细、局部查询列表、最终入 prompt 的上下文元数据、以及 pinned scope 变更**一起带给服务端的结构化请求体。

同一轮还能把 `RecordPromptRequest` 的风险面收紧：对象槽位里除 `metadata/request/prompt_id/timestamp` 外，还显式留有 `ip(+0x30)`、`inference_address(+0x40)`、`provider_source(+0x50)`、`api_server_address(+0x58)`、`firstline_model(+0x68)`、`unified_prompt_components(+0x80)`、`cortex_trajectory_reference(+0x88)`。也就是说，服务端除了看上下文刷新审计，还能把**请求 IP、推理入口、API server 地址、模型路由、统一 prompt 组件以及 trajectory 引用**联动起来做关联分析。再往 telemetry extension 看，`CommandUsageMetadata` 还会独立携带 `command`、`selection`、`request_source`、`provider_source`、`command_prompt`、`prompt_components`；而当前看到的 `redactCommandUsageMetadata` 只显式清掉 `command / selection / completion / command_prompt / prompt_components`，**未见对应 `provider_source` 清零写入**。因此从风险/审计角度，更稳的说法应是：**route 标签（如 `COMMAND_GENERATE / COMMAND_EDIT`）在遥测侧大概率会保留，即便原始 command/selection 文本被 redaction。** 此外，`ApiServerClient.RecordCommandUsage` 还会对 `TAB_JUMP(11)` 额外 clone 并清空 `selection / completion / prompt` 后再进入 prototext/logging 路径，说明不同 route 在下游审计链里还存在**差异化脱敏策略**。

又把三个最像“上下文细账”的字段类型补实了：`local_codebase_queries` 是 `repeated string`；`context_module_stats_json` 是单个 JSON string；`code_context_counts` 虽然名字像 source enum map，但其 protobuf tag 已直接表明 request 级是 **string-key + varint-value** 的 map，而 `shared.(*ContextModuleState).GetContextItemCountBySource` 内部实际生成的是 `runtime_mapassign_fast32(...)` 的 **int32-key** 计数 map。换句话说，客户端在真正外发 `RecordContextRefreshRequest` 前，高概率还会做一层**内部 source code -> 对外字符串键**的归一化。并且 `CodeContextSource.String` (`0x10071c790`) 现在已知直接调用 `protoimpl.Export_EnumStringOf(...)`；所以如果后续 builder 真复用 `.String()` 来造 key，服务端看到的会更像 **proto enum canonical name**，而不是某套自定义短名。

配套地，`context_module_stats_json` 若被填入，当前静态 schema 已能收紧到：`ContextModuleStats` 顶层含 `context_module_state_stats / code_context_item_index_stats / get_stats_latency_ms / context_module_age_s`；前者细到 `cci_per_source_bytes / active_document_bytes / other_open_documents_bytes`，后者细到 `all_ccis_bytes / num_ccis_tracked / term_frequency_map_bytes / num_terms_tracked / file_to_cci_map_bytes / num_files_tracked / last_modified_bytes / hash_map_bytes`。这意味着服务端潜在不仅能看到“用了哪些上下文”，还可以看到**上下文模块与索引结构的容量/体量统计**。另外，wrapper 级反汇编已直接表明：`RefreshContextForAutocomplete` 与 `RefreshContextForCacheWithDocument` 都把常量 `1` 送进 `completionRefreshContextHelper`，而 `RefreshContextForChatCompletions` 送的是 `5`；结合 `ContextRefreshReason` 枚举，这意味着“上下文缓存 with document” 在审计侧更像 **AUTOCOMPLETE refresh 的变体**，不是单独的 cache reason。 同样值得区分的是，completion cache 侧 `getCachableContext` 最终复用的也是 `ContextModuleResult`，目前只见 `retrieved_cci_with_subranges / active_document / open_documents` 写入，未见 `running_terminal_commands / browser_state_snapshot / local_node_state`。因此这条缓存上下文更偏代码/文档面，不像浏览器或终端风控快照。

---

## 3. 关键风控机制详解

### 3.1 x-cloudaicompanion-trace-id

二进制字符串分析确认，`language_server` 的相关静态代码/错误路径里出现过此头：

```
x-cloudaicompanion-trace-id
```

这是 Cloud AI Companion 的分布式追踪标识符。静态代码和错误路径都能看到它，但 **2026-03-12 live 核心/控制面样本没有抓到该头**。因此当前更稳的表述是：它属于**静态/错误路径候选信号**，不能再直接写成“当前官方客户端每个请求都必发”。

### 3.2 三层 UA 交叉验证

`GenerateContentRequest` 包含独立的 `user_agent` protobuf 字段（field 6, bytes），由 `v1internal_prediction_service_go_proto.(*GenerateContentRequest).GetUserAgent` 确认。

Google 后端可以进行**三层 User-Agent 交叉验证**：

| 层 | 来源 | 值 |
|----|------|-----|
| HTTP 头 | `User-Agent` header | `antigravity/<ver> <ext>/<ver>` |
| Protobuf 体 | `user_agent` (field 6) | protobuf 内嵌 UA 字符串 |
| 审计日志 | `caller_supplied_user_agent` | 请求元数据的 UA |

如果三者不一致，后端可以检测到请求伪造。

**X-Goog-* 系列 HTTP 头：**

二进制中确认存在以下 Google API 标准头：

| 头名称 | 说明 | 风控相关性 |
|--------|------|-----------|
| `X-Goog-Api-Client` | 按请求面区分：历史 startup-style 为 `gl-node/22.21.1`；核心/控制面不应硬编码该头，通用库字符串 `gccl/1.72.0` / `gdcl/0.261.0` 只算旁证 | **高** — 标识客户端库 |
| `X-Goog-User-Project` | 静态/旧路径候选；2026-03-12 live 样本未见 | **候选** |
| `X-Goog-Request-Reason` | 静态候选 | **候选** |
| `x-goog-request-params` | 静态/旧路径候选；2026-03-12 live 样本未见 | **候选** |
| `x-goog-api-key` | API Key 替代认证 | **低** — OAuth 模式下不使用 |
| `x-goog-sherlog-Link` | 调试日志链接 | **低** — 仅调试 |

这些头在静态上能与 AuthProvider 虚表 `+0x48` 挂钩，但当前 1.20.5 live 样本没有把它们表现成核心链必发头。

**AuthProvider 完整接口：**

ARM64 反汇编 + Go 符号分析确认 AuthProvider 接口有 7 个方法：

| 方法 | 说明 | SetHTTPHeaders 状态 |
|------|------|-------------------|
| `GetTokenSource()` | OAuth token 管理 | - |
| `GetCAICProject()` | 返回 cloudaicompanion_project | - |
| `GetHTTPClient()` | 返回 HTTP 客户端 | - |
| `GetUserAgentName()` | 返回 `"antigravity"` (11B, 硬编码) | - |
| `GetEndpointURL()` | 返回 API endpoint URL | - |
| `IsEval()` | 返回是否为评估模式 | - |
| `SetHTTPHeaders()` | **空操作 (4B return)** | 三个实现均为空 |

三种 AuthProvider 类型：`ProductCodeAssistClientAuthProvider`（IDE 产品版），`StandaloneCodeAssistClientAuthProvider`（独立版），`CLICodeAssistClientAuthProvider`（CLI 版）。

### 3.3 CSRF Token

extension.js → language_server 的本地通信通过 CSRF token 保护：

```javascript
// extension.js 中
this.csrfToken = crypto.randomUUID();
// 所有本地 HTTP 请求必须携带此 token
// 不匹配则返回 403
```

**流程：**
1. extension.js 生成 `csrfToken = crypto.randomUUID()`
2. 启动 language_server 时传入 csrfToken
3. language_server 的 `CsrfInterceptor.validateRequest()` 验证每个请求
4. csrfToken 存入 Discovery File（含 httpsPort, httpPort, lspPort）供重连

Go 侧的 `CsrfInterceptor` 实现了 Connect RPC 的三个 Wrap 方法：
- `WrapUnary` (0x1010f55f0)
- `WrapStreamingClient` (0x1010f5850)
- `WrapStreamingHandler` (0x1010f5a50)

### 3.4 cloudaicompanion_project

Protobuf struct tag 提取确认多个消息中包含 `cloudaicompanion_project` 字段：

```protobuf
// 出现在多个请求消息中，field number 1-3（不同消息）
string cloudaicompanion_project = 1;  // 或 2, 3（oneof）
bool user_defined_cloudaicompanion_project = 4;  // 是否用户自定义项目
```

此字段由 `AuthProvider.GetCAICProject()` 方法返回，标识当前用户的 Cloud AI Companion 项目。后端可通过此字段关联用户身份。

### 3.5 request_id 多态性

`request_id` 在不同请求中有不同的类型和字段号。Go 符号表确认以下 getter 方法：

| 消息 | Getter 方法 | Field # | 类型 |
|------|------------|---------|------|
| GenerateCodeRequest | `GetRequestId` | bytes,2 | string |
| CompleteCodeRequest | `GetRequestId` | bytes,3 | string |
| GenerateChatRequest | `GetRequestId` | bytes,2 | string |
| SearchSnippetsRequest | `GetRequestId` | - | string |
| TransformCodeRequest | `GetRequestId` | - | string |
| InternalAtomicAgenticChatRequest | `GetRequestId` | - | string |
| MigrateDatabaseCodeRequest | `GetRequestId` | - | string |
| RecordCodeAssistMetricsRequest | `GetRequestId` | - | string |
| RecordMQueryRequest | `GetRequestId` | - | string |
| CancelRequestRequest | `GetRequestId` | - | string |
| CortexStepBrowserGetNetworkRequest | `GetRequestId` | - | string |
| RpcResponse | `GetRequestId` | - | string |

实现上不要再假设 `request_id == 纯 UUID v4`；行为结论统一以 `docs/02-authentication.md` 第 9 节为准，这里只保留“哪些消息带 `request_id`”的风控视角。

### 3.6 trace_id 分布

`trace_id` 出现在至少 12 种不同的消息中，Go 符号 + protobuf struct tag 双重确认：

> **live 边界：** 下表是 schema / 风控视角，不等于当前 1.20.5 live 全部都会外发。尤其 `InlineCompletionAccepted / InlineCompletionOffered` 当前 live 已被 `conversationOffered` 完全取代。

| 消息 | Field # | 类型 | 说明 |
|------|---------|------|------|
| InlineCompletionAccepted | 1 | bytes | 补全被接受 |
| InlineCompletionOffered | 1 | bytes | 补全被展示 |
| ConversationOffered | 4 | bytes | 对话被展示 |
| ConversationInteraction | - | bytes | 对话交互 |
| Completion | - | bytes | 补全结果 |
| CompletionDelta | 1 | bytes | 补全增量 |
| ServerProcessingDetails | 13 | bytes | 服务端处理详情 |
| RetryInfo | - | bytes | 重试信息 |
| HandleStreamingCommandResponse | - | bytes | 流式命令响应 |
| ProvideCompletionFeedbackRequest | - | bytes | 补全反馈 |
| GetChatMessageResponse | - | bytes | 聊天消息响应 |
| (oneof variant) | 5/9 | bytes | 作为 tid 别名的 oneof |

**风控意义：** trace_id 用于将同一次操作的所有请求/响应串联。2API 应为每次操作生成唯一 trace_id 并在相关的 Metric 上报中保持一致。

### 3.7 RecordCodeAssistMetrics 真实结构（已修正）

> **关键修正**: `RecordCodeAssistMetricsRequest` 顶层不是 oneof，而是 `repeated CodeAssistMetric metrics`；事件 oneof 位于 `CodeAssistMetric.event`。

```protobuf
message RecordCodeAssistMetricsRequest {
  string project = 1;
  string request_id = 2;
  ClientMetadata metadata = 3;
  repeated CodeAssistMetric metrics = 4;
}

message CodeAssistMetric {
  google.protobuf.Timestamp timestamp = 1;
  oneof event {
    InlineCompletionAccepted inline_completion_accepted = 2;
    InlineCompletionOffered inline_completion_offered = 3;
    ConversationOffered conversation_offered = 4;
  }
  map<string, string> metric_metadata = 10;  // JSON alias "md"
}

message InlineCompletionOffered {
  string trace_id = 1;
  int64 result_count = 2;
  string language = 3;
  CompletionMode completion_mode = 4;
  google.protobuf.Duration display_length = 5;
  ActionStatus status = 6;
  CompletionMethod completion_method = 7;
  google.protobuf.Duration response_latency = 8;
  int64 response_received_index = 9;
}
```

**风控意义：**
- `trace_id` 字段号不是旧文档的 `4/6/2`，而是 `InlineCompletionOffered=1`、`InlineCompletionAccepted=1`、`ConversationOffered=4`
- 事件上报需要 `timestamp + event oneof`，不能再按旧文档构造“顶层 metric”
- `metric_metadata` 属于 `CodeAssistMetric`（JSON alias `md`），不是 `InlineCompletionOffered` 自身字段

### 3.8 Sentry 错误上报

language_server 集成了 Sentry 错误上报系统：

- `UploadToSentry`, `UploadToSentryContext`, `UploadToSentryOnce`
- `NewSentryErrorInterceptor` — Connect RPC 拦截器，自动上报 RPC 错误
- `ExperimentSentryPayload` — 通过实验控制采样率
- Sentry 上报包含栈信息和错误上下文，**理论上可以泄露非官方客户端的异常信息**

---

## 4. 封号根因分析

基于完整逆向（含五轮 Ghidra 反编译、ARM64 反汇编、Go 符号分析、二进制字符串/protobuf 分析、70+ RPC 端点分析），最可能的封号原因排序：

**[致命级] 立即被拒或封禁：**

1. **OAuth Client ID 错误** — 使用了错误的 Client ID，后端直接拒绝
2. **device_fingerprint 缺失** — 服务端通过 `has_fingerprint_set` 检查，缺失即异常
3. **ide_type = 0** — 发送 IDE_UNSPECIFIED，后端识别为非官方客户端
4. **User-Agent 不匹配** — 官方格式 `antigravity/<ver> <ext>/<ver>`，不匹配被拒

**[高危级] 短期内触发封禁：**

5. **启动层 `X-Goog-Api-Client` 缺失或核心/控制面伪造旧值** — 启动层应为 `gl-node/22.21.1`；核心/控制面不应硬编码旧猜测值
6. **三层 UA 交叉验证失败** — HTTP UA、proto user_agent (field 6)、audit caller_supplied_user_agent 不一致
7. **三层 UA / body / metrics 行为不一致** — 当前 live 更能说明实现差异，不能再把未观测到的静态候选头当作唯一高危项
8. **把静态候选头误当作当前必发头** — 会把实现带偏到错误的请求面
9. **缺少 loadCodeAssist 握手** — 正常客户端启动必发
10. **FetchAdminControls 未调用/未遵守** — 服务端策略推送 13 个开关，不遵守可被检测
11. **PlanInfo 配额超限** — `monthly_prompt_credits` / `monthly_flow_credits` 超限
12. **`disable_codeium` 被服务端设置** — User 对象中的直接禁用标志
13. **多用户共享代理 IP** — `httpproxy` 检测代理 + `RequestMetadata.caller_ip` 后端记录来源 IP，多账号同 IP 关联封禁
14. **Sentry 错误上报暴露异常** — `ExperimentSentryPayload` 动态采样，服务端可 100% 监控特定 RPC 方法的错误，proto 解析错误/未知字段会直接暴露 2API

**[中危级] 累积触发风控：**

15. **`cloudaicompanion_project` 缺失/错误** — 后端依赖此字段关联用户和项目
16. **RecordCodeAssistMetrics 缺失/格式错误** — 补全后必须上报
17. **platform = 0** — PLATFORM_UNSPECIFIED 异常
18. **多设备共用 fingerprint** — UUID 应每设备唯一
19. **5 缓存系统不同步** — AdminControls / LoadCodeAssist / UserInfo / Models / PeopleAPI
20. **`user_defined_cloudaicompanion_project` 标志不一致** — 区分自动/手动项目配置
21. **`rateLimitExceeded` 频繁触发** — Google API 429 限流
22. **`UploadErrorTraces` / `RecordProfilingData` 特征异常** — 异常错误堆栈和性能特征
23. **`session_id` 模式异常** — 应为 FNV-1a 哈希十进制字符串，非随机 UUID
24. **`caller_supplied_user_agent` 三层 UA 不一致** — Google RequestMetadata 审计记录
25. **产品事件缺失或 payload 异常** — 扩展侧 29 种 `ProductEventType` 与宿主 `sendAnalyticsAction` 共同构成前端事件面；`SUPERCOMPLETE_FILTERED/TAB_JUMP_FILTERED` 带 `reason`，`BROWSER_OPEN` 带 `source`，宿主还会带 `recentFolder* / workspace_* / plugin_id / extensionIds / page/carouselStep / settingId / artifact_*`，频繁事件受 `RECORD_PRODUCT_EVENT` gate
26. **内部 conversation_id / cascade_id 关联异常** — 只针对内部会话/轨迹追踪，不等于要把 `conversationId` 注入外部请求体
27. **`X-Goog-Api-Client` 不能再硬写死** — Node.js 启动层仍是 `gl-node/22.21.1`；但核心/控制面当前不应硬编码 `gl-go/<ver> gccl/<ver>`，通用库字符串只算旁证，真实主链是否发送仍未闭环
28. **`RecordCascadeUsage` 配额不一致** — prompt_credits_used/flow_credits_used 与实际使用不匹配
29. **`RecordChatRequestRecord` 缺失** — 聊天审计记录不上报
30. **`has_used_antigravity` 与请求不匹配** — 首次使用但历史标记为 false
19. **user_denylist URL 黑名单绕过** — 被检测到访问被禁 URL
20. **版本号过旧** — ideVersion 与最新版本差距过大
21. **遥测完全缺失** — 所有 Record* 端点不发送
22. **`CASCADE_ENFORCE_QUOTA` 配额检查** — 实验系统启用严格配额
31. **Unleash 上下文字段异常** — `load_score`/`country`/`continent`/`time_zone` 不匹配或缺失
32. **流式响应 `x-goog-sherlog-Link` 未处理** — 后端期望客户端正确处理调试追踪头
33. **`GetUnleashContextFields` 未定期调用** — 服务端依赖此 RPC 推送动态上下文
