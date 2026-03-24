# 2API 模拟实现清单

> 本文档合并自《Antigravity 完整逆向分析》第 15 节、第 24.16 节、第 25.7 节及新增修复项，按优先级统一整理。

---

## 先分层：启动层 ≠ 核心层

| 层 | 发起方 | 典型接口 | 关键特征 |
|----|--------|----------|----------|
| 历史 startup-style | `extension.js` / `main.js` | `loadCodeAssist`、`fetchAvailableModels`、`onboardUser`（2026-03-06 已抓） | UA 带 `google-api-nodejs-client/10.3.0`；snake_case metadata；发送 `X-Goog-Api-Client: gl-node/22.21.1` |
| 当前 live 控制/核心层 | `language_server` | `generateContent`、`streamGenerateContent`、`countTokens`、`recordCodeAssistMetrics`、`recordClientEvent?`、`fetchAdminControls`，以及 2026-03-12 抓到的极简 `loadCodeAssist / fetchAvailableModels / fetchUserInfo` | `protojson.Marshal` 默认 lowerCamelCase + 字符串枚举；当前 live 样本只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`，不要再默认带 `X-Goog-*` |

> 根因不是“少几个字段”，而是**把 Node.js 启动层和 Go LS 核心层混成了一套协议**。2API 必须按层分别模拟。

## P0 — 致命（不修复必封号）

| 项目 | 正确断言 |
|------|--------|
| OAuth Client ID | **`884354919052-36trc1jjb3tguiac32ov6cod268c5blh`** |
| device_fingerprint | 每账户生成 UUID v4 并持久化 |
| ide_type | **9** (`ANTIGRAVITY`) |
| platform | **2** (`DARWIN_ARM64`) 或对应值 |
| loadCodeAssist 启动层签名 | 历史 startup-style 为 `daily-cloudcode-pa.googleapis.com` + Node.js UA (`google-api-nodejs-client/10.3.0`) + snake_case metadata；当前 1.20.5 live 还抓到极简 `antigravity/...` + camelCase metadata |
| Content-Type | **`application/json`**（精确 16 字节） |
| JSON 字段名格式 | 启动层使用 snake_case metadata + `project`；核心层使用 `protojson.Marshal` 的 lowerCamelCase |
| 枚举序列化 | 枚举使用字符串名（`"ANTIGRAVITY"`，不是 `9`） |
| fetchAvailableModels 方法 | **POST**；历史 startup-style 为 `{"project":"<project-id>"}`，当前 1.20.5 live 也抓到极简 `antigravity/...` surface |
| request_type | 静态映射是 `1=chat, 2=context_check, 3=plan, 4=command, 5=agent, 6=eval, 8=mquery, 9=generate_commit_message, 10=checkpoint, 11=fastapply`；但 **当前 2026-03-12 live 只抓到 `agent / tab / tab_jump / checkpoint`**。`Execute/ExecuteStream` 共用 `buildRequest -> geminiToAntigravity`，`resolveAntigravityRequestType` 优先级为 `req.Metadata.antigravity_request_type > opts.Metadata.{antigravity_request_type,request_type,requestType,type} > payload.{requestType,request_type,type} > image/tools/chat fallback` |

---

## P1 — 高优先级

| 项目 | 实现方式 |
|------|---------|
| User-Agent | **按请求面区分**：历史 startup-style 使用 `antigravity/... google-api-nodejs-client/10.3.0`；当前 live 核心/控制面使用 `antigravity/<metadata_version> darwin/arm64` |
| `X-Goog-Api-Client` | **按请求面区分**：启动层 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo` 使用 `gl-node/22.21.1`；Go LS 核心链与 `fetchAdminControls` 当前不要硬编码 `gl-go/%s gccl/%s`，也不要继续保留旧猜测值 `gl-go/1.27.0 gccl/0.225.0`。现实现侧又补了一条边界：`requestExecutionHeaders(...)` 只会透传 `Anthropic-Beta / Anthropic-Version`，不会把入站 `X-Goog-Api-Client` 带进 executor |
| `X-Goog-User-Project` | **从“当前必发”降级为静态/旧路径候选**；2026-03-12 live 样本未出现 |
| `x-cloudaicompanion-trace-id` | **从“当前必发”降级为静态/错误路径候选**；2026-03-12 live 样本未出现 |
| `project` | 在请求 proto 中设置正确的 CAIC 项目 ID（语义上即 cloudaicompanion_project） |
| `user_agent` (proto field 6) | 在 GenerateContentRequest body 中设置 UA（三层 UA 交叉验证） |
| loadCodeAssist 启动请求 | 首次连接时至少保证 `POST /v1internal:loadCodeAssist` 可用；历史 startup-style 与当前极简 live 两种形态都应视为兼容面 |
| ideVersion 一致性 | 跟踪最新 Antigravity 版本 |
| RecordCodeAssistMetrics | 每次补全/对话后上报；顶层是 `metrics[]`，事件在 `CodeAssistMetric.event` oneof。**当前 2026-03-12 live 样本里 57 条全是 `conversationOffered`**，按 `initiationMethod=TAB/AGENT/<missing=checkpoint>` 区分来源；`inlineCompletionOffered/Accepted` 仅保留为 schema 能力 |
| `request_id` | 按原行为生成唯一 `request_id`；不要硬编码成纯 UUID。**当前 live 前缀直接等于 `requestType`**：`agent/<epoch_ms>/<trajectory_id>/<step>`、`tab/<uuid>`、`tab_jump/<uuid>`、`checkpoint/<uuid>`；静态里的 `chat_model_name -> model_name` 归一化只保留为 builder-internal 线索 |
| `countTokens` 请求面 | 不要简单当成 `generateContent` 的同体请求；当前实现与静态结论都支持：`countTokens` 与 `generateContent` 共用 `resolveUserAgent / setGoogleAPIHeaders / baseURL fallback`，但请求体走独立 `/v1internal:countTokens`，并在发送前显式删除顶层 `project / model` 与 `request.safetySettings`；该差异当前已由 `internal/runtime/executor/antigravity_executor_counttokens_test.go` 运行时验证 |
| `fetchAdminControls` 请求面 | **改为当前 live**：`POST /v1internal:fetchAdminControls` + `{"project":"..."}`；headers 当前只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding` |
| `fetchUserInfo` 请求面 | **改为当前 live**：`POST /v1internal:fetchUserInfo`；2026-03-12 样本请求体是 `{}`。`{"project":"..."}` + `gl-node/22.21.1` 仅保留为历史 startup-style 形态 |
| `fetchAvailableModels` 请求面 | 当前至少要兼容两种样本：历史 startup-style `{"project":...}` + `gl-node/22.21.1`，以及 2026-03-12 极简 `antigravity/...` surface |
| `onboardUser` 请求面 | 应实现成 startup-layer **POST** `/v1internal:onboardUser`；当前实现已运行时验证 body 为 `tierId + metadata{ide_type, ide_version, ide_name, platform}`，并同样携带 `X-Goog-Api-Client: gl-node/22.21.1` 与 `Client-Metadata` |
| `loadCodeAssist` 请求面 | 当前至少要兼容两种样本：历史 startup-style（snake_case metadata + `gl-node/22.21.1`）与 2026-03-12 极简 live（camelCase metadata + 无 `X-Goog-Api-Client`） |
| **缓存行为模拟** | 2API 必须实现三态缓存（miss→forceRefresh, fresh→return, stale→return+backgroundRefresh），且在 token 变更时调用 ClearAndRefresh 清空全部 5 个缓存 |

### 当前已由运行时 harness 覆盖

| 类别 | 主线 | 当前已验证 |
|------|------|-------------|
| 核心链 | `generateContent` | `v1internal:generateContent` / `v1internal:streamGenerateContent?alt=sse` 的 URL、方法、关键 headers、请求体关键字段面 |
| 核心链 | `countTokens` | 独立 `/v1internal:countTokens` 路径，以及发送前删除 `project / model / request.safetySettings` |
| 核心控制面 | `fetchAdminControls` | **2026-03-12 live 已抓到** `POST /v1internal:fetchAdminControls` + `{"project":"..."}`；现有 harness 的 GET 假设已过时 |
| 核心控制面 | `recordCodeAssistMetrics` | **2026-03-12 live 已抓到**：57 条全为 `conversationOffered`；`inlineCompletionOffered` 仅保留为 schema 能力 |
| 核心控制面 | `recordClientEvent` | `POST /v1internal:recordClientEvent`、`project + ideType + metric.eventType`、`5m` debounce |
| 控制面兼容层 | `fetchUserInfo` | 2026-03-12 live 为 `POST /v1internal:fetchUserInfo` + `{}`；历史 startup-style 样本曾为 `{"project":...}` |
| 控制面兼容层 | `fetchAvailableModels` | 当前至少需兼容历史 startup-style 与 2026-03-12 极简 live 两种请求面 |
| 控制面兼容层 | `loadCodeAssist` | 当前至少需兼容历史 startup-style（snake_case）与 2026-03-12 极简 live（camelCase）两种请求面 |
| startup-layer | `onboardUser` | `POST /v1internal:onboardUser`、`tierId + metadata{ide_type, ide_version, ide_name, platform}` |

这些路径当前都已在仓内测试中覆盖到：
- URL / 方法
- 关键 headers
- 请求体关键字段面或 payload 分流

### 其它高优先级静态结论

| 项目 | 实现方式 |
|------|---------|
| **Prompt Cache 支持** | **当前 live 基线：** 请求体无 `cacheRequestOptions`，缓存命中通过 SSE `usageMetadata.cachedContentTokenCount` 返回，断点信息通过 `recordTrajectoryAnalytics` 事后上报。`ChatMessagePrompt.promptCacheOptions` / `system_prompt_cache_options` 等仅保留为静态 schema 能力，不再作为当前 faithful 2API 的必注入字段 |
| **v1internal 包装层完整实现** | GenerateContent 确认：先设 project + user_agent，再 `protojson.Marshal` 整个 v1internal 请求 |
| **Token 变更检测** | `savingTokenSource` 用 `memequal` 比较 AccessToken 内容，变更触发 5 缓存全刷新 |
| **GetChatMessage 特殊路径** | Tab 补全 (`field[0x30]==1`) 走 `getChatMessageTabModel`；另有 BYOM 特例：`Model` 枚举 `0x146 (= MODEL_GOOGLE_GEMINI_INTERNAL_BYOM)` 若无 override 会直接报错。关联对象短串 `LLAMA_WITH_SPECIAL` 结合 `Cascade/Windsurf` prompt 片段、`fetchAvailableModels` 中普通模型的同名 tokenizer 类型，以及本地 registry 零命中任何 `byom/internal_byom` 短名，当前更像 prompt/templater 或 tokenizer/type 家族，不是可直接套用的外部 model 短名；抓包中的 `gemini-2.5-flash-lite` 当前只对齐到 `MODEL_PLACEHOLDER_M19 + API_PROVIDER_INTERNAL`，也不能直接代替 `0x146` |
| **DiscardUnknown=true** | 响应 JSON 允许未知字段（向前兼容），2API 代理转发响应时无需严格验证字段 |
| **模型停止序列** | 已静态确认 ChatML=`<|im_end|>,<|im_start|>`、DeepSeek=`<｜end▁of▁sentence｜>`、Llama3/ChatTranscript=`[]` |
| **Unleash 特性标志模拟** | URL: `https://antigravity-unleash.goog/api/`, context 含 load_score/country/continent/time_zone |

---

## P2 — 中优先级

| 项目 | 实现方式 |
|------|---------|
| FetchAdminControls 调用 | 启动时调用并缓存，每 5 分钟刷新；当前 1.20.5 live 样本响应体为 `{}`，因此字段面仍需更多样本确认 |
| GetUserStatus / PlanInfo | 如需完整复刻 language_server 的本地聚合能力，再实现这条 internal/local 视图；不要再从 `loadCodeAssist`/`fetchUserInfo` 直接期待这些字段 |
| 5 缓存系统同步 | Token 变更时 5 个缓存全部 ClearAndRefresh |
| UserContext 模拟 | 合理的 acceptance_rate (0.3-0.65)、编辑节奏 |
| RecordClientEvent | 定期发送 `ACTIVE_EDITOR_CHANGED` / `SHOW_NEXT_COMPLETION` 等；当前实现已运行时验证为 `POST /v1internal:recordClientEvent`，payload 固定为 `project + ideType + metric.eventType`，并带本地 debounce |
| RecordOpportunities | 记录补全机会（有 API 调用必须有对应的机会记录） |
| `trace_id` (proto) | 在 protobuf 消息体中设置一致的分布式追踪 ID |
| `metric_metadata` | 补全指标元数据（map<string,string>） |
| `conversation_id` | 仅保留为对话上下文/internal key 语义；**不要注入 `StreamGenerateContent` 请求体**，也不要再误写成 `GenerateChatRequest field 13` |
| 请求间隔控制 | 模拟自然编辑节奏 |
| 版本自动同步 | 定期检查最新版本号 |
| **HTTP 200 唯一成功码** | `doGetAndUnmarshal` 和 `doRequestAndUnmarshal` 都只认 HTTP 200 为成功，2API 应同样严格检查 |
| **printDebugInfo trace headers** | 保留 `x-goog-sherlog-Link` / `x-cloudaicompanion-trace-id` 的错误路径调试能力，但不要再把它们写成当前成功响应必有字段 |
| **x-goog-sherlog-Link 响应处理** | 确认后端响应包含调试追踪头，需正确读取和处理 |
| **GetUnleashContextFields RPC** | 定期从后端获取 load_score/country/continent/time_zone 动态上下文 |

---

## P3 — 低优先级

| 项目 | 实现方式 |
|------|---------|
| ~~代理 IP 隔离~~ | ✅ 已实现：`auth.ProxyURL` 字段支持每账户独立代理（SOCKS5/HTTP/HTTPS），录入账号时配置即可 |
| Sentry 错误抑制 | 确保 proto 消息格式正确，避免解析错误被 Sentry 上报 |
| `user_defined_cloudaicompanion_project` | 对于自动获取的 project，此值应为 false/0 |
| 速率限制处理 | 收到 429 时指数退避，避免频繁触发 `rateLimitExceeded` |
| `session_id` FNV-1a 哈希 | 对输入计算 FNV-1a 64-bit 哈希，`FormatUint(hash, 10)` 转十进制字符串 |
| `caller_supplied_user_agent` 一致 | 确保 RequestMetadata UA 与 HTTP UA + proto user_agent 三者一致 |
| `ThinkingConfig` 正确传递 | Gemini 2.5 模型需正确设 thinking_budget/supports_thinking |
| Agent 模式参数限制 | "agent" 类型遵守 temp/top_p/candidate_count/FuncDecls 上限 |
| 核心层 `x-goog-api-client` 主链闭环 | `codeassistclient.setHeaders` 只格式化 `User-Agent` 并在 POST 时补 `Content-Type`，再把 header map 交给 AuthProvider `+0x48`；函数体内无 `x-goog-api-client` key，`gl-go/%s gccl/%s` 不是必需项 |
| `enabled_credit_types` | **schema-only**：v1internal GenerateContentRequest field 8, `Credits.CreditType` 枚举；当前 1.20.5 live `streamGenerateContent` 未观察到该字段 |
| `RecordCascadeUsage` 配额上报 | 每 Cascade 步骤上报 prompt_credits_used + flow_credits_used |
| `RecordChatRequestRecord` 审计 | 聊天请求的 start_time/end_time/request_uid 审计记录 |
| `user_prompt_id` | **schema-only**：v1internal GenerateContentRequest field 5；当前 1.20.5 live `streamGenerateContent` 未观察到该字段 |
| `has_used_antigravity` 标志 | GetUserStatus 返回, 标识是否曾使用 Antigravity |
| **ExperimentSentryPayload 采样控制** | 服务端可动态调整 Sentry 采样率，异常采样行为可被检测 |
| **DisableUnleash 字段 (field 38)** | UserSettings 中的 Unleash 禁用标志需正确传递 |

---

## 不需要实现

| 项目 | 原因 |
|------|------|
| 鼠标轨迹模拟 | 确认不存在此风控机制 |
| 复杂设备指纹哈希 | fingerprint 只是 UUID v4 |
| 特殊 TLS 指纹 | Go 标准 net/http 库 |
| gRPC 协议切换 | 确认 LS→Backend 走 HTTP REST |
| Cortex 浏览器轨迹 | 仅 Agent 功能，与 API 代理无关 |
| CSRF Token 模拟 | 仅保护本地 RPC，2API 直接调用后端无需此 token |
| Sentry 上报本身 | 不上报不会直接封号，但错误应该被抑制避免上报异常 |

---

## 覆盖度矩阵（深度分析后更新）

| 领域 | 原覆盖度 | 现覆盖度 | 变化 |
|------|---------|---------|------|
| HTTP 请求核心链路 | 95% | **99%** | +4% |
| X-Goog-* 头精确值 | 70% | **95%** | +25% |
| ID 生成逻辑 | 30% | **90%** | +60% |
| 流式 SSE 协议细节 | 60% | **90%** | +30% |
| 模型停止序列映射 | 10% | **85%** | +75% |
| Google 内部 logging | 0% | **80%** | +80%（无需实现） |
| Agent/tool_code 格式 | 40% | **75%** | +35% |
| Seat Management 协议 | 50% | **85%** | +35% |
| 二级端点 schema | 20% | **80%** | +60% |

## 剩余仍需确认项

> 详见 `13-dead-angle-analysis.md` 的完整推导。下表仅列出仍需外部验证的项目。

> 本仓库内继续静态推进的最高优先级只有两项：`range1` 的上游产品语义，以及 `request_source(+0x48)` 更上游的 UI/状态赋值源。

| 项目 | 方法 | 状态 |
|------|------|------|
| gccl 精确版本号 | Ghidra xref + rodata string header | 🟡 已静态提取出**通用库**版本：`gccl/1.72.0`（BigQuery）/ `gdcl/0.261.0`（gensupport）；当前实现与测试都进一步支持“核心链既不主动设置，也不接受入站透传该头”，但原始 CodeAssist 主链是否真的发送仍未闭环 |
| GetStopPatternsForModel 精确返回值 | Ghidra + rodata 原始字节提取 | ✅ ChatML / DeepSeek / 空 slice 分支已静态确认（Gemini 主路径仍不受影响） |
| GenerateChatRequest 完整字段列表 | `cloudcode.proto` raw descriptor 直接解析 | ✅ field 1-15 已静态确认 |
| loadCodeAssist 二次握手触发条件 | 更深入反编译 | ✅ 已推导（项目/tier 重定向） |
| 29 种 ProductEventType payload | extension.js / workbench 静态分析 | ✅ 已静态确认：扩展侧 29 种 `ProductEventType` 统一经 `sendAnalyticsAction(eventName, payload, durationMs, experiments)`；显式 payload 仅稳定命中 `BROWSER_OPEN.source`、`SUPERCOMPLETE_FILTERED.reason`、`TAB_JUMP_FILTERED.reason`；宿主 workbench 另有 22 处直发调用，已可按空工作区欢迎页 / workspace refresh / cascade plugin page+config / onboarding carousel / settings 基类 / app icon modal / artifact view 打开链分层 |
| `provider_assigned_message_id` 标准 chat producer | 运行时返回体验证 | 🟡 标准 chat 已无新的高价值静态候选；仅余 tab-model 首帧 `TabChatResponse.response` 的隐式带入可能 |
| session_id FNV-1a 哈希输入 | Ghidra + 2API 实测 | ✅ `device_fingerprint`（持久化 UUID v4） |
| user_agent proto field 6 值 | ARM64 反汇编确认 | **已确认** = `"antigravity"` (11B) |
| model 字段格式 | `BuildGenerateContentRequest` 静态分析 | ✅ 常规主路径使用短 model ID；override 特例已收紧为 BYOM（`0x146 = MODEL_GOOGLE_GEMINI_INTERNAL_BYOM`）。`LLAMA_WITH_SPECIAL` 这条已追到的对象链更像 prompt/templater 配置，不宜误当作外部短名/UI 名称；剩余问题已逼近仓外配置/运行时验证边界 |
| enabled_credit_types 映射 | 反编译 BuildGenerateContentRequest | ✅ 已推导（Agent=双credit） |
| Unleash 行为 | 反编译 setContextFields | ✅ 已推导（2API 不需要连接） |
| RecordCodeAssistMetrics 流程 | `metrics.proto` raw descriptor + 函数链静态分析 | ✅ 顶层/事件结构与核心触发流程已静态确认 |
| CompletionMode/Method 枚举值 | `metrics.proto` raw descriptor 直接解析 | ✅ CompletionMode=5 个值；CompletionMethod=5 个值 |

## 2API 参考实现代码片段

```go
import (
    "fmt"
    "net/http"
)

func setAntigravityCoreHeaders(req *http.Request, metadataVer string) {
    req.Header.Set("User-Agent", fmt.Sprintf("antigravity/%s darwin/arm64", metadataVer))
    if req.Method == "POST" {
        req.Header.Set("Content-Type", "application/json")
    }
    // 当前 2026-03-12 live 样本里，不再默认给核心/控制面注入
    // X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id。
}
```
