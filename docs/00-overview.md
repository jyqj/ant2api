# Antigravity 逆向工程文档

> 当前 live 基线：Antigravity 1.20.5（`capture-insights-20260312.md` + `tools/captures/capture_20260312_*.json`）
> 历史静态/抓包基线：Antigravity 1.19.6 (app 1.107.0, arm64)
> 日期：2026-03-12
> 方法：Ghidra 12.0.3 反编译 + ARM64 反汇编 + Go 符号恢复 (113091 函数) + extension.js 静态分析 + protobuf struct tag 提取 + 二进制字符串分析 + raw descriptor 直接提取/解析 + mitmproxy 抓包（2026-03-06 Node.js/Unleash；2026-03-12 核心/控制面 live 流量）+ Go LS 二进制 strings 大规模提取
> 分析轮次：17 轮（保留既有反编译成果，并以 2026-03-12 真实抓包对 live 行为重新校准）
> 二进制：`language_server_macos_arm` (Go 1.27, Mach-O arm64, 151MB)

---

## 证据优先级与阅读方式

当前文档统一按以下优先级解释冲突：

1. **2026-03-12 真实抓包（最高优先级）**
   - 代表当前 1.20.5 客户端的真实出站请求/响应。
   - 关键来源：仓库根目录 `capture-insights-20260312.md` 与 `tools/captures/capture_20260312_105745.json`、`tools/captures/capture_20260312_112453.json`。
2. **2026-03-06 历史抓包**
   - 主要覆盖早期 startup-layer 与 Unleash 行为，适合作为历史对照，不再默认代表当前核心链。
3. **静态反编译 / raw descriptor / strings**
   - 适合恢复 schema、枚举、调用链、隐藏 RPC、内部对象布局。
   - 一旦与 2026-03-12 live 抓包冲突，必须降级为“静态候选 / schema 能力 / 待运行时验证”，不能继续写成“当前客户端一定这样发”。

---

## 勘误：对早期分析的重大修正

以下是本次 Ghidra 深度反编译和 extension.js 分析后，对此前推断的关键纠正：

| 早期推断 | 修正后事实 | 证据来源 |
|----------|-----------|---------|
| LS→Google 走 gRPC/HTTP2/Protobuf | **HTTP REST + protojson**（Go `net/http`） | Ghidra: `postCodeAssistBackendRequest` 使用 `net/http.NewRequestWithContext("POST"...)` |
| Content-Type 为 `application/json; charset=utf-8` | **`application/json`**（精确 16 字节） | Ghidra: `setHeaders` 中 DAT 长度 0x10 |
| device_fingerprint 是硬件信息哈希 | **不是硬件哈希**；它本质上是 extension 持久化的安装实例 ID（UUID v4，`deviceFingerprint = installationId`） | extension.js: `getOrGenerateInstallationId()` + `ExtensionStorage["codeium.installationId"]` + `deviceFingerprint = installationId` |
| ide_type 应为 IDE_TYPE_JETSKI (10) | **ANTIGRAVITY (9)** | Ghidra: `buildClientMetadata` 硬编码 `*(iVar4 + 8) = 9` |
| Platform 只有 DARWIN/LINUX/WINDOWS | **5 个值**，区分 AMD64/ARM64 | extension.js + Ghidra ASCII 比对逻辑 |
| IdeType 枚举含 VIM/NEOVIM/JUPYTERLAB | **不存在这些值**（那是另一套枚举） | extension.js 明确定义 0-14 |
| 鼠标轨迹被采集用于风控 | **当前无静态证据支持**；命中的 `mouse/keyboard/device` 相关符号集中在 Cortex / 浏览器自动化链（如 `browser_pb.SerializablePageState.GetAgentMousePosition`、`language_server/browser.(*Operator).MouseDown/MouseUp/highlightMouseMoveByCoordinates`、`playwright.(*mouseImpl).Move/Down/Up`），不是本机鼠标采集 | LS 二进制未见 AppKit/IOKit/AXUIElement 输入链；命中族主要落在 `exa/browser_pb/browser.proto`、`language_server/browser`、`playwright_go` / CDP browser domain |
| SetHTTPHeaders 设置认证头 | **空函数（4 bytes, return）** | Ghidra: 三个 AuthProvider 实现均为空 |
| LS→Google 可能走 gRPC | **确认走 HTTP REST**，gRPC 仅用于 extension→LS 本地通信 | Ghidra: 所有后端请求通过 `net/http.Client.do()` |
| fetchAvailableModels 为 GET | **POST**（含 project 请求体） | ARM64: fetchAvailableModels 调用 doRequestAndUnmarshal (POST) |
| JSON 字段名为 snake_case | **lowerCamelCase**（protojson.Marshal 默认选项） | ARM64: MarshalOptions 全零 → UseProtoNames=false |
| 枚举值为数字 | **字符串名**（如 `"ANTIGRAVITY"` 不是 `9`） | ARM64: MarshalOptions.UseEnumNumbers=false |

### 二次勘误：基于实际 2API 实现踩坑的修正

以下是在 2API 实际实现过程中发现的、之前文档中推测不符合实际的关键问题：

| 早期推断/推测 | 修正后事实 | 证据来源 | 危害等级 |
|--------------|-----------|---------|---------|
| CreditType 枚举名为 `CREDIT_TYPE_PROMPT` / `CREDIT_TYPE_FLOW` / `CREDIT_TYPE_FLEX` | **二进制中不存在这些字符串**；只找到 `CREDIT_REASON_UNSPECIFIED`。实际 API 接受**整数值** `[1]` / `[1,2]`，不接受字符串枚举名 | 二进制 extraction 零匹配 + 2API 实测 API 拒绝字符串名 | **致命** |
| `enabledCreditTypes` 使用字符串枚举数组如 `["CREDIT_TYPE_PROMPT"]` | 若未来某条非当前 live 分支真的发送该字段，**必须使用整数数组** `[1]`（非 agent）或 `[1,2]`（agent）；但当前 1.20.5 live `streamGenerateContent` 未观察到该字段 | 2API 实测 + 二进制中无 `enabledCreditTypes` 字段名 + 2026-03-12 live 抓包 | **致命** |
| `request_type` 为标准 protobuf 枚举，序列化为大写字符串如 `"CHAT"` / `"AGENT"` | **实际使用小写字符串**；静态映射表里可见 `"chat" / "agent" / "plan"` 等，但当前 1.20.5 live 只实际观察到 `agent / tab / tab_jump / checkpoint` | ARM64 + 2026-03-12 live 抓包 | **高** |
| `requestId` 为纯 UUID v4 | **并非单一格式**：当前 1.20.5 live 已抓到 `agent/<epoch_ms>/<trajectory_id>/<step>`、`tab/<uuid>`、`tab_jump/<uuid>`、`checkpoint/<uuid>`；静态主路径里仍保留两段/四段/`image_gen/...` builder 线索。此前 `range1` 里看似“纯 UUID”的分支现已确认只是**发送后流式 `ChatToolCall.id` fallback**，不再属于请求侧 `request_id` | 2026-03-12 live 抓包 + Ghidra | **中** |
| `provider_assigned_message_id` 可由 chat 流直接给出 | **标准 chat 仍未静态命中显式 producer**：remote `GetChatMessage.func1/func2` 与 local `getChatMessageLocal.func1.1` 都只覆盖到 `response_model`，`CompletionDelta` 现有字段面也不到这颗字段；**tab-model** 则只保留一条隐式路径：`protojson.Unmarshal(v1internal.TabChatResponse)` 后先直接发**完整** `TabChatResponse.response`，若服务端 `response` 自带该字段，可被通用反序列化带入；后续 fan-out 子帧已收成窄字段子集，不再作为主要候选 | GetChatMessage.func1/func2 + getChatMessageLocal.func1.1 + getChatMessageTabModel.func1 + TabChatResponse.response | **中（已逼近运行时验证边界）** |
| `session_id` 哈希输入为 `machineId` 或 workspace 路径 | **实际输入为 `device_fingerprint`（UUID v4）** | 2API 实测：使用 device_fingerprint 作为 FNV-1a 种子有效 | **中** |
| `GenerateContentRequest.session_id` 会由前端显式填写 | **当前更支持不显式填写**：前端 bundle 里的 `sessionId` 命中主要落在 diff-session、Unleash context 与第三方 HTTP/TLS 库字段，未形成该顶层请求键的正向 builder 证据 | 前端 bundle 语义分类 + schema/tag | **中** |
| `conversationId` 存在于 `GenerateContentRequest` | **不存在**；二进制 extraction 未在 GenerateContentRequest 的 proto tag 中找到此字段 | 二进制 extraction 零匹配 | **中** |
| `cacheRequestOptions` 存在于 v1internal 层请求 | **当前 1.20.5 live 请求体未出现该字段**；更稳的解释是它只保留为静态/schema 候选，而 `cacheBreakpoints/systemPromptCache` 属于 `recordTrajectoryAnalytics` 里的事后元数据。仓内 `addPromptCacheFields()` 只能视作历史兼容注入，不再等价于官方当前行为 | 2026-03-12 live 抓包 + 二进制 struct tag/getter | **中** |
| `GenerateContentRequest` 的 `cached_content / labels / model_armor_config / service_account / uniserve_endpoint_override / global_endpoint_*` 会由前端显式填写 | **当前更支持不显式填写**：对本机前端 bundle `dist/extension.js`、`out/media/chat.js`、`app/out/jetskiAgent/main.js` 做精确键名扫描后，上述 camelCase/snake_case 键均为 `0` 命中；现阶段仅能确认 schema 存在，不支持前端显式赋值 | 前端 bundle 精确键名零命中 + schema getter/tag | **中** |
| `GenerateContentRequest.endpoint` 会由前端显式填写 | **当前更支持不显式填写**：本机应用包里唯一稳定命中的 `endpoint` 语义是启动参数 `--cloud_code_endpoint`，未见 `GenerateContentRequest.endpoint` 同级 JSON/build 写点 | extension.js 参数拼装 + 前端 bundle 精确键名扫描 | **中** |
| `content_checksum` 需要作为请求体字段发送 | **当前更支持它是响应侧元数据**：它属于 `cortex_pb.CacheBreakpointMetadata.content_checksum`，随 `ChatModelMetadata.chat_start_metadata` 这一层返回；尚无稳定静态证据表明客户端必须在请求里主动填写 | strings + getter 名 + message 邻接关系 | **中** |
| Node.js 启动层与 Go LS 核心层使用相同的 `X-Goog-Api-Client` | **不能再这样写**：启动层 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo` 继续使用抓包值 `gl-node/22.21.1`；但 Go 核心主链与 `fetchAdminControls` 当前实现都已收口到不硬编码 `X-Goog-Api-Client`，`gl-go/... gccl/...` 字符串只在 BigQuery / gensupport / gax 等通用库支线出现 | mitmproxy + `codeassistclient.setHeaders` + 仓内 header helper 调用面 | **高** |
| `gccl` 版本号为 `0.225.0` | **错误**：当前二进制能静态提取到的只是通用库版本——`gccl/1.72.0`（BigQuery init）与 `gdcl/0.261.0`（gensupport）；CodeAssist 主链是否发送 `gccl` 头仍未闭环 | Ghidra xref + rodata string header 提取 | **中** |
| `fetchUserInfo` 缓存刷新方法为 GET | **POST**；且 2026-03-12 的当前 live 极简样本请求体是 `{}`，`{"project":"..."}` 仅保留为历史 startup-style 形态 | 历史抓包 + 2026-03-12 live 抓包 | **中** |
| `generateContent` 请求体格式已由反编译完全确认 | **现在已有 2026-03-12 live 抓包补齐核心请求体/headers**；反编译仍然重要，但不再是唯一依据 | `capture-insights-20260312.md` + `capture_20260312_*.json` + 运行时 harness | **中-高** |
| `model` 字段使用短名称如 `"gemini-2.5-pro"` | **常规主路径已由 `BuildGenerateContentRequest` 静态确认**；override 特例已收紧到 `Model` 枚举 `0x146 = MODEL_GOOGLE_GEMINI_INTERNAL_BYOM`。进一步追到其关联对象后，短字符串字段是 `LLAMA_WITH_SPECIAL`，但嵌套载荷是 `Cascade/Windsurf` 系统提示语片段，说明这条链更像 prompt/templater 配置，而不是可直接回填到 `model` 字段的外部短名/UI 名称；`agent-model` 与该特例无静态闭环 | Ghidra: `BuildGenerateContentRequest` + `GetChatMessage` + `codeium_common_pb.map.init.11` + `PTR_DAT_108e0d708` | **中（已逼近仓外配置/运行时验证边界）** |

### 三次勘误：穷举二进制搜索后对推测可信度的降级

以下是对 `extraction_results.txt` 进行穷举关键词搜索后，发现之前"推导"实际毫无二进制证据的项目：

| 之前声称 | 搜索关键词 | 搜索结果 | 修正后评估 | 影响 |
|---------|-----------|---------|-----------|------|
| gccl 版本 `0.225.0`（"2026 Q1 版本范围推测"） | `gl-go/%s gccl/%s` 调用链 + rodata string header | 已提取到 **通用库** 版本 `gccl/1.72.0`（BigQuery）与 `gdcl/0.261.0`（gensupport），但 CodeAssist 主链未闭环到该头 | 🟡 旧值 `0.225.0` 已废弃；只剩“主链是否真的发 gccl 头”未定 | 中 — 实现时先不要硬编码旧猜测值 |
| CompletionMode 枚举 | `metrics.proto` raw descriptor | Ghidra rawDescGZIP.func1 + 直接解析成功 | ✅ 已确认：`UNKNOWN/LANGUAGE_CLIENT/TYPEOVER/TYPEOVER_NEWLINE/TRANSFORM_CODE` | 低 — 仅影响 metrics |
| stop patterns `<|im_end|>` / `<|im_start|>` / `<｜end▁of▁sentence｜>` | Ghidra templater 反编译 + rodata 原始字节提取 | 直接落地具体字面量 | ✅ ChatML / DeepSeek / 空 slice 分支已确认 | 低 — Gemini 主路径不使用 |
| GenerateChatRequest field 1-15 | `cloudcode.proto` raw descriptor | Ghidra rawDescGZIP.func1 + 直接解析成功 | ✅ field 1-15 精确字段号/类型/JSON name 已确认 | 低 — 2API 不使用 GenerateChatRequest |
| generateContent 请求体格式 | 4 次 mitmproxy 抓包 + `buildRequest` 运行时测试 + 2026-03-12 live 抓包 | **现在已有真实上游抓包**；运行时 harness 仍保留工程验证价值，但不再是唯一依据 | 🟢 已有 live upstream | **高** — 最核心 API |

### 四次勘误：基于 2026-03-12 真实抓包的 live 基线重排

以下结论应视为**当前 1.20.5 的 live 基线**，优先级高于旧版抓包与纯静态推导：

| 旧写法 | 当前 live 基线 | 证据 |
|--------|---------------|------|
| `requestType=chat/plan` 是标准聊天主路径 | **Fast / Planning 都是 `requestType=agent`**；实际只抓到 `agent / tab / tab_jump / checkpoint` | `capture-insights-20260312.md` + `capture_20260312_112453.json` |
| 核心/控制面应发送 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id` | **2026-03-12 live 样本未出现这些头**；当前只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding` | `capture_20260312_105745.json` + `capture_20260312_112453.json` |
| `fetchAdminControls` 是 GET | **当前 live 为 POST `{"project":"..."}`**；且现有样本响应体是 `{}` | `capture-insights-20260312.md` + `capture_20260312_105745.json` |
| Prompt Cache 由请求体 `cacheRequestOptions` 驱动 | **当前 live 请求体无 cache 字段**；缓存命中来自 SSE `usageMetadata.cachedContentTokenCount`，断点信息通过 `recordTrajectoryAnalytics` 事后上报 | `capture-insights-20260312.md` + `capture_20260312_112453.json` |
| `recordCodeAssistMetrics` 当前主要分流到 `inlineCompletionOffered` | **2026-03-12 抓到的 57 条 metrics 全部是 `conversationOffered`**，按 `initiationMethod` 区分 `TAB / AGENT / checkpoint` | `capture_20260312_112453.json` |
| `fetchUserInfo` 当前固定发送 `{"project":"..."}` | **2026-03-12 live 样本请求体是 `{}`**；`{"project":"..."}` 只保留为历史 startup-style 样本 | `capture_20260312_105745.json` + `capture_20260312_112453.json` |
| `request_id` 首段当前应从 `chat_model_name -> model_name` 解释 | **当前 live request id 首段就是 requestType**：`agent/...`、`tab/...`、`tab_jump/...`、`checkpoint/...` | `capture-insights-20260312.md` + `capture_20260312_112453.json` |

### 当前已由运行时 harness 覆盖的 2API 主线

- **核心链**：`generateContent`、`countTokens`
- **核心控制面**：`fetchAdminControls`、`recordCodeAssistMetrics`、`recordClientEvent`
- **startup-layer**：`fetchUserInfo`、`fetchAvailableModels`、`loadCodeAssist`、`onboardUser`

这些路径当前都已在仓内通过运行时测试覆盖到至少一层：`URL/方法`、关键请求头、请求体关键字段面或 payload 分流。逐项摘要见 `docs/11-2api-checklist.md`。

### 当前剩余缺口

- **当前语料内还能继续追的**：`range1` 的更上游产品语义（标准 chat 偏聊天面板/对话消息流，BYOM 偏命令/Cascade 流），以及 `request_source` 在扩展 UI/状态层的更上游赋值源；内置扩展 `dist/extension.js` 现已命中 **5** 处 `requestSource:` 写位，且全部是 `DEFAULT / TERMINAL / SUPERCOMPLETE / SUPERCOMPLETE / TAB_JUMP` 这五个常量字面量，当前未见 `.requestSource=` 或计算属性覆写，因此更像“入口链标签”而非独立业务开关
- **已到仓外/运行时验证边界**：`MODEL_GOOGLE_GEMINI_INTERNAL_BYOM (0x146)` 的外部短名/UI 名称、`provider_assigned_message_id` 标准 chat producer、`gccl` 主链归属
- **仍需重新校正的仓内实现/测试**：旧 harness 对 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id`、`fetchAdminControls=GET`、`metrics=inlineCompletionOffered` 的假设，已与 2026-03-12 live 抓包冲突

---

## 文档索引

| 文件 | 内容 |
|------|------|
| `00-overview.md` | 总览、版本信息、勘误表 |
| `01-architecture.md` | 三层架构、通信协议、REST 端点、后端环境 |
| `02-authentication.md` | OAuth、AuthProvider、Token 管理与变更检测、ID 生成算法（trace-id/request_id/user_prompt_id） |
| `03-http-wire-format.md` | HTTP 请求头、protojson 序列化、request_type 枚举、SSE 流式协议、X-Goog 头精确值与 gccl 分析、错误响应格式 |
| `04-protobuf-schemas.md` | Protobuf 消息定义（Metadata、GenerateContentRequest、Prompt Cache、completeCode/generateCode/agenticChat schema、PromptTemplaterType/CreditType 枚举） |
| `05-risk-control.md` | 完整风控信号表、封号根因分析 |
| `06-cache-system.md` | 5 缓存系统、三态状态机、Token 变更刷新 |
| `07-telemetry-events.md` | 遥测事件体系、指标上报、Sentry 错误上报、Clearcut 内部 Logging |
| `08-rpc-endpoints.md` | 完整 RPC 端点图谱（90+ 端点、7 个服务） |
| `09-feature-flags.md` | Unleash 功能开关、实验系统、Connect RPC 本地传输 |
| `10-server-controls.md` | 服务端策略：AdminControls、PlanInfo、UserStatus、URL 黑名单、Seat Management 协议 |
| `11-2api-checklist.md` | 2API 模拟实现清单（P0-P3 优先级）、覆盖度矩阵、参考实现代码 |
| `12-function-analysis.md` | Ghidra/ARM64 反编译函数清单与详细分析、StopPatterns 完整映射、tool_code/bot-%s/People API |
| `13-dead-angle-analysis.md` | 2API 死角分析与补全：session_id 哈希输入、user_agent proto 值、model 格式、credit_types 映射、Unleash 评估、Metrics 流程 |
| `14-capture-findings.md` | 2026-03-06 历史抓包：Node.js startup-layer + Unleash 发现（需与 2026-03-12 live 基线对照阅读） |
| `15-binary-analysis.md` | Go LS 二进制逆向：构建信息、X-Goog-Api-Client、核心 `/v1internal:*` 端点集合、Proto 包、17 组枚举定义、50+ 模型列表、语言枚举、2API 影响 |
| `../capture-insights-20260312.md` | **当前 1.20.5 live 基线**：核心/控制面真实请求体、headers、metrics、trajectory analytics、Prompt Cache 运行时行为 |

---

## 关键文件路径

| 组件 | 路径 |
|------|------|
| 主进程 | `Contents/Resources/app/out/main.js` (7.6MB) |
| 核心扩展 | `Contents/Resources/app/extensions/antigravity/dist/extension.js` (3MB) |
| Language Server | `Contents/Resources/app/extensions/antigravity/bin/language_server_macos_arm` (151MB) |
| JetskiAgent UI | `Contents/Resources/app/out/jetskiAgent/main.js` (10.7MB) |
