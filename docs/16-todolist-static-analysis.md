# `todolist.csv` 反编译复核结论

> 本文把 `todolist.csv` 中仍有价值的静态问题分成三类：
> 1. 已由现有反编译结果确认
> 2. 仍可继续靠反编译推进
> 3. 需要仓外/运行时验证
>
> **阅读边界：** 本页主要保留静态结论。凡与 `capture-insights-20260312.md` 或 `tools/captures/capture_20260312_*.json` 冲突之处，一律以 2026-03-12 live 抓包为准，并在本文中降级为“静态候选”或“已被 live 推翻的旧结论”。

---

## 1. 已可由现有反编译结果基本确认

这些项目的**结构、调用链、序列化方式或触发条件**，已经能从现有 Ghidra 结论中直接落出来；抓包最多只是旁证，不再是主路径。

### T01 `generateContent` 完整请求体

`generateContent` 的请求体骨架已由现有反编译结果确认，不属于“必须抓包才能确认”的项目。

- `codeassistclient.BuildGenerateContentRequest` (`0x1014e9840`) 负责组装内层 `aiplatform.master.GenerateContentRequest`
- `codeassistclient.GenerateContent` (`0x1014ed3d0`) 负责补齐外层 `v1internal.GenerateContentRequest.project/user_agent` 后整体 `protojson.Marshal`
- `doRequestAndUnmarshal` (`0x1014f90b0`) 已确认 JSON 规则是 **lowerCamelCase + 字符串枚举**，并且走 **HTTP POST**

**现阶段已静态确认的内容：**

- 外层 `v1internal.GenerateContentRequest` 的 8 个字段
- 内层 `aiplatform.master.GenerateContentRequest` 的 15 个字段
- `project` / `user_agent` 的填充来源
- `request_type` / `enabled_credit_types` 的装配位置
- 消息转 `Content` 的主循环、`role=user/model` 的分派、`session_id` 的装配位置
- 仓内运行时 harness 还直接验证了 `v1internal:generateContent` / `v1internal:streamGenerateContent?alt=sse` 的 URL 与部分字段面；但其中关于 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id / enabledCreditTypes` 的旧假设，已被 2026-03-12 live 抓包推翻

未闭环的只剩少量值级问题：
- 内层 `endpoint / labels / model_armor_config / service_account` 等可选字段未见前端显式写入；前端 bundle 对对应 camelCase / snake_case 键均为零命中，`endpoint` 唯一稳定语义是启动参数 `--cloud_code_endpoint`
- `tool_config` 的稳定命中落在 `jetskiAgent` 的 `plannerConfig.toolConfig` / trajectory state 解析链，不构成 `GenerateContentRequest.tool_config` 顶层请求写点
- `contents / system_instruction / generation_config` 的前端顶层构造证据未闭环
- `session_id` 的前端 `sessionId` 命中主要落在 diff-session、Unleash context 与第三方 HTTP/TLS 库字段，不构成 `GenerateContentRequest.session_id` 顶层请求写点
- 当前 2API 代码里的 `generateRequestID()` 曾修成两段 `<normalized(model_string)>/<uuid>`；**这正是需要被 2026-03-12 live 基线纠正的旧实现方向**，当前正确目标应回到 `<requestType>/...`
- 内层 `model` 是否永远与外层相同，仍是剩余未闭环点

T01 的状态是：**主体结构已确认，只剩少量值级问题**。

### T04 `streamGenerateContent` SSE 响应格式

**结论：** 该项可以直接由反编译确认，不需要再依赖抓包当作首选方法。

现有结论已经明确：

- `StreamGenerateContent` 走 **HTTP POST**，不是 WebSocket / gRPC stream
- `sendStreamRequest` 负责发请求
- `deserializeStreamResponse` (`0x1014f9a60`) 对 **2xx** 做成功路径处理，对非 2xx 提取错误体和追踪头
- 成功路径把 response body 包装成 `bufio.Scanner`，按**文本行**消费

因此当前可静态确认：

- `Content-Type = text/event-stream`
- `Transfer-Encoding = chunked`
- 消费模型是 **Scanner 按行读**，即 SSE 文本流
- 终止条件是 **EOF / 连接关闭**，不是显式的 gRPC trailer 结束

对 2API 来说，这已经足够决定解析器实现方向。抓包只适合拿来做“线上长什么样”的对照，不再是必要前置。

### T11 `countTokens` 主链边界

- `countTokens` 与 `generateContent` 共用同一套 `resolveUserAgent / setGoogleAPIHeaders / baseURL fallback / HTTP/1.1 transport` 基础设施，但请求面不是简单复用 `buildRequest(...)`
- `CountTokens` 走独立 `antigravityCountTokensPath = /v1internal:countTokens`
- payload 仍先经 `sdktranslator.TranslateRequest(..., false)` 与 `thinking.ApplyThinking(...)`
- 但发送前会显式删除：
  - 顶层 `project`
  - 顶层 `model`
  - `request.safetySettings`
- 运行时测试 `internal/runtime/executor/antigravity_executor_counttokens_test.go` 已覆盖该差异
- `countTokens` 是**共享头/路由基础设施、但请求体字段面独立收窄**的一条旁支

### T12 `fetchAdminControls` 请求面

- 这项已被 **2026-03-12 live 抓包直接改写**
- 当前 live 请求面是独立 **POST** `/v1internal:fetchAdminControls`
- body 为 `{"project":"<project-id>"}`
- headers 当前只稳定看到：
  - `Authorization`
  - `User-Agent`
  - `Content-Type`
  - `Accept-Encoding`
- 旧的 GET + `X-Goog-User-Project / x-goog-request-params` 结论应删除，不再作为当前实现依据

### T15 `fetchAvailableModels` 请求面

- `fetchAntigravityModelsUpstream(...)` 走 startup-layer：
  - `POST /v1internal:fetchAvailableModels`
- body 规则已由运行时测试覆盖：
  - 有 project → `{"project": "<project-id>"}`
  - 无 project → `{}`
- 头部当前为：
  - `Authorization`
  - `Content-Type: application/json`
  - `User-Agent`
- 历史 startup-style 额外见到：
  - `X-Goog-Api-Client`
  - `Client-Metadata`
- 2026-03-12 live 极简样本未再出现：
  - `X-Goog-User-Project`
  - `x-goog-request-params`
- 它与 `fetchUserInfo / loadCodeAssist` 一样，归到 startup-layer，不属于核心链 `setGoogleAPIHeaders-only` 请求面

### T16 `loadCodeAssist` 请求面

- `loadCodeAssist` 走 `fetchAntigravityStartupPOST(...)`
- 请求方法为：
  - `POST /v1internal:loadCodeAssist`
- 请求体核心已由运行时测试覆盖：
  - `metadata = { ide_type, ide_version, ide_name }`
- 头部同样属于 startup-layer：
  - `Authorization`
  - `Content-Type: application/json`
  - `User-Agent`
  - 历史 startup-style 还见到 `X-Goog-Api-Client` / `Client-Metadata`
  - 2026-03-12 live 极简样本未再出现 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id`
- `parseLoadCodeAssistSnapshot(...)` 稳定提取：
  - `cloudaicompanionProject`
  - `currentTier.id/name`
  - `paidTier.id/name`
  - `allowedTiers[*].isDefault -> userTierId`

### T17 `onboardUser` 请求面

- `AntigravityAuth.OnboardUser(...)` 走 startup-layer：
  - `POST /v1internal:onboardUser`
- body 形状已由运行时测试覆盖：
  - `tierId`
  - `metadata = { ide_type, ide_version, ide_name, platform }`
- 头部同样属于 startup-layer：
  - `Authorization`
  - `Content-Type: application/json`
  - `User-Agent`
  - `X-Goog-Api-Client`
  - `Client-Metadata`
- 成功路径会从 `response.cloudaicompanionProject` 提取 project，兼容：
  - `{"id":"..."}`
  - 或直接 string

### T18 `fetchUserInfo` 请求面

- `fetchUserInfo` 走 startup-layer helper：
  - `POST /v1internal:fetchUserInfo`
- 2026-03-12 live 样本请求体是：
  - `{}`
- `{"project":"<project-id>"}` 仅保留为历史 startup-style 形态
- 头部同样属于 startup-layer：
  - `Authorization`
  - `Content-Type: application/json`
  - `User-Agent`
  - 历史 startup-style 还见到 `X-Goog-Api-Client` / `Client-Metadata`
  - 2026-03-12 live 极简样本未再出现 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id`
- 因此它应与 `fetchAvailableModels / loadCodeAssist / onboardUser` 一样，归到 startup-layer，而不是误并入核心链 `setGoogleAPIHeaders(...)` 请求面

### T13 `recordCodeAssistMetrics` 请求面

- `buildAntigravityMetricsPayload(...)` 分成两支：
  - 静态 schema 能力里可分 `conversationOffered / inlineCompletionOffered`
  - **但 2026-03-12 live 已抓到的 57 条实际请求全部是 `conversationOffered`**
- 当前 live 来源分布：
  - `TAB` = 45
  - `AGENT` = 8
  - `<missing>` = 4（checkpoint）
- 实际发送统一走 `fetchAntigravityCorePOST(..., /v1internal:recordCodeAssistMetrics, ...)`
- 请求面已由运行时测试覆盖：
  - 方法 `POST`
  - `Content-Type: application/json`
  - 当前 live headers 只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`
  - 不带 `X-Goog-Api-Client`

### T14 `recordClientEvent` 请求面

- `recordAntigravityClientEventIfDue(...)` 统一走 `fetchAntigravityCorePOST(..., /v1internal:recordClientEvent, ...)`
- payload 形状已由运行时测试覆盖：
  - `project`
  - `ideType = ANTIGRAVITY`
  - `metric = { eventType }`
- 请求头沿用核心链：
  - `Authorization`
  - `Content-Type: application/json`
  - `User-Agent`
  - 当前 live 样本只稳定看到 `Accept-Encoding`
- 不带 `X-Goog-Api-Client`
- 同一 `eventType` 受本地 `minInterval` debounce，默认窗口 `5m`

### T05 `recordCodeAssistMetrics` 请求格式

**结论：** 该项的**请求框架**已能靠反编译确认；不必先抓包。

当前已知：

- `recordCodeAssistMetrics` (`0x1014efd20`) 调用链为：
  `buildClientMetadata()` → `getCAICProject()` → 组装 `RecordCodeAssistMetricsRequest` → `doRequestAndUnmarshal()`
- `RecordCodeAssistMetricsRequest` 的 oneof 布局已经明确：
  `inline_completion_accepted = 2` / `inline_completion_offered = 3` / `conversation_offered = 4`
- `InlineCompletionOffered` / `InlineCompletionAccepted` 的核心字段位点已在现有 proto 复原里落出来

因此这项真正没闭环的不是“请求格式”，而是：

- `CompletionMode` 的**精确枚举值**
- 少量业务字段在不同补全场景下的真实取值差异

所以 T05 应拆成两层：

- **请求结构：已由反编译确认**
- **枚举值/场景值：继续做定点逆向或最后再抓包**

### T13 `loadCodeAssist` 二次握手触发条件

**结论：** 现有反编译已足够支持“项目 / tier 重定向触发二次请求”的判断，抓包不再是主验证方式。

核心依据是 `fetchLoadCodeAssistResponse` 的双阶段行为分析：

- 首次请求返回后，客户端会检查响应中的项目 / 订阅 / tier 相关信息
- 满足条件时，会重建请求并再次发起 `loadCodeAssist`

这类条件判断是**控制流问题**，反编译比抓包更可靠，因为抓包只能看见“发生了”，反编译能看见“为什么会发生”。

### T15 `gccl-invocation-id` / `gccl-attempt-count`

**结论：** 对 Antigravity 的核心 Go LS 请求路径，现有反编译已经足够给出**工程上可落地**的判断：

- `doRequestAndUnmarshal` 是**单次 HTTP 调用**，没有客户端层的显式 retry loop
- 成功条件是 **HTTP 200**；失败直接返回错误
- 也就是说，在当前主路径里，`attempt-count` 从静态角度看就是 **1**

仍需保留的谨慎点是：

- 头格式来自 Google Cloud Go SDK transport / gax 侧
- 若底层 transport 自己做了透明重试，`gccl-invocation-id` 的跨重试复用规则仍无法仅凭当前文档 100% 钉死

但对于 2API 当前的“**不做重试**”实现，静态结论已经足够支撑：

- `gccl-invocation-id`：每请求新值
- `gccl-attempt-count`：固定 1

---

## 2. 仍可继续靠反编译推进，不应先抓包

这些项目**不是已经解决**，但它们的下一步应当仍然是**定点逆向**，而不是回到“先抓包再说”。

### T03 内层 `aiplatform.master.model` 的精确写法

- `GetChatMessage` (`0x1014e52d0`) 的 override-required 分支仍成立：当 ModelInfo kind code 为 `0x146` 且 override 槽位（`+0x40`）为空时，直接报 `Model %v requires model info override`
- `codeium_common_pb.map.init.11` 已把 `0x146` 精确闭环到 `Model` 枚举 `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM`
- 二进制字符串层还存在 `BYOM model info override is nil when model id is BYOM` 与多条 `WithAllowBYOM` helper，进一步说明这是 **BYOM 特例链**，不是通用聊天主路径
- `0x10209a546 = agent-model` 仅是无关字面量，不能再当作 `0x146` 或 override 特例的静态名字证据
- `PTR_DAT_108e0d708 -> 0x108e57500` 这条 `0x146` 关联对象链继续追下去后，能看到短字符串字段 `LLAMA_WITH_SPECIAL`
- `LLAMA_WITH_SPECIAL` 还额外 xref 到 `mquery.NewExternalMQueryProvider`，进一步说明它更像 provider / templater 名，而不是外部短名 / UI 名称
- 其 nested 对象 `0x108e51360` 的两段长字符串分别是 `You are Cascade...` 与 `Exclusively available in Windsurf...`，说明这条链更像 prompt/templater 配置，而不是可直接回填的外部短名 / UI 名称
- 抓包侧还能再补一条交叉负证据：`fetchAvailableModels` 中**已捕获的普通公开模型**当前也都落在 `LLAMA_WITH_SPECIAL` 这一 tokenizer 类型下；因此这串字面量至少**不是 BYOM 独占标识**，更不适合继续回猜成 BYOM 的外部短名 / UI 名称
- 本地实现侧也能再补一条负证据：`antigravity2api/internal/registry/model_definitions_static_data.go` 当前显式登记了公开短名 `gemini-2.5-flash-lite`，但**零命中**任何 `byom / internal_byom` 短名。这说明现有可见 short ID 集合里，至少没有一颗直接对齐 `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM` 的显式别名；也就是说，`0x146` 不能草率回填成当前 registry 里的某个现成短名。
- 同时也不要把 `gemini-2.5-flash-lite` 回猜成 `0x146`：抓包里它当前对应的是 **`MODEL_PLACEHOLDER_M19 + API_PROVIDER_INTERNAL`**，而不是 `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM`；这说明“内部 provider”与“BYOM 特例枚举”不是同一个概念层。
- `BuildGenerateContentRequest` 仍存在直接写入 `"model"` 的装配点（`0x1014ea6d8`），主线没有“必须改成完整 resource path”的新证据
- 这条“内层 model 到底写什么”已继续压实：`BuildGenerateContentRequest` 内部当前已可直接看到，它先取一颗 `ModelInfo` 指针，再读 `chat_model_name(+0x60/+0x68)`；若其长度为 0，则回退 `model_name(+0x38/+0x40)`。也就是说，**内层 `aiplatform.master.model` 的字符串真值当前更像 `chat_model_name` 优先、空时回退 `model_name`**，而不是某条独立的 resource path 或另一颗未命名 short ID
- 还能看到 `BuildGenerateContentRequest` 直接消费 `ModelInfo.tool_formatter_type(+0x78)` 与 `prompt_templater_type(+0x74)` 两张映射表；其中一条分支还会在 formatter 映射结果为 **`agent`** 时再进一层 templater 选择。这进一步支持：BYOM 那条 `LLAMA_WITH_SPECIAL` / `You are Cascade...` 链更像 **formatter / templater / prompt 配置**，而不是内层 `model` 本身的外部 short ID
- 因此“**常规 generateContent 主路径下两层都使用同一个短 model ID**”仍是当前最符合反编译结果的解释

**剩余未钉死的点：**

- `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM (0x146)` 的外部短 model ID / UI 名称当前仍未在本地 registry、抓包模型表或二进制字符串里显式出现。
- `LLAMA_WITH_SPECIAL` 当前更像 templater / prompt / tokenizer-type 家族标识，不应继续回猜成 `0x146` 的外部短名 / UI 名称。
- `API_PROVIDER_INTERNAL` 这层公开短名（如 `gemini-2.5-flash-lite`）也不能直接拿来代替 `0x146`；“完整 resource path” 假设仍无正证据支撑。

所以这项现在更准确的表述应是：**继续跟 BYOM 特例的短名/入口集合，而不是再回到“主路径是不是 resource path”这个旧猜测上。**

### T06 / T08 `CompletionMode` 精确枚举值 —— 已解决

已通过 Ghidra 找到 `metrics.proto` 的 raw descriptor：

- `file_google_internal_cloud_code_v1internal_metrics_proto_rawDescGZIP.func1` (`0x100710500`)
- `CompressGZIP(&UNK_10220a3ca, 0x1adc, 0x1adc)`

直接提取并解析 `metrics.proto` 后，`InlineCompletionOffered.CompletionMode` 真值为：

- `UNKNOWN = 0`
- `LANGUAGE_CLIENT = 1`
- `TYPEOVER = 2`
- `TYPEOVER_NEWLINE = 3`
- `TRANSFORM_CODE = 4`

因此 T06 / T08 已从“descriptor 级别待逆向”转为**已静态确认**。

### T07 各 `request_type` 的 `request_id` 前缀模式

本项的规范层结论已前移到 `docs/02-authentication.md` 第 9 节，这里只保留仍有价值的补充证据：

- `map.init.0` 已精确落地：`1=chat, 2=context_check, 3=plan, 4=command, 5=agent, 6=eval, 8=mquery, 9=generate_commit_message, 10=checkpoint, 11=fastapply`
- 全局 `DAT_108eb3ed0` 同时被 `map.init.0` / `StreamGenerateContent` / `GetImageGeneration` 引用，说明它至少参与了 `request_type`/首段归一化相关逻辑
- `StreamGenerateContent`：第 4 参数非 nil → `%v/%v/%v/%v`；第 4 参数 nil → `%v/%v`；两条路径都会写回外层 `GenerateContentRequest.request_id`
- **但当前 live 请求面已经给出更高优先级结论**：`request_id` 首段直接等于 `requestType`，即 `agent / tab / tab_jump / checkpoint`
- 因此，上面的 `<normalized(string)>` 解释只能保留为静态 builder-internal 线索，不能继续当作当前 live 实现依据。第 2 段仍是 `epoch ms`
- `StreamGenerateContent` 的四段路径中，第 3/第 4 段已可继续收紧为 helper 对象的 string（`+0x08/+0x10`）与 int32（`+0x1c`）字段
- `GetStreamingExternalChatCompletions.func1.4` 里 `+0x08/+0x10`、`+0x1c`、`+0x30/+0x38` 确实是分开填入的；但在当前已收口的主路径里，BYOM 本身走的是 **nil 第 5 参** 分支，所以这些 helper 槽位主要应继续理解为 `BuildGenerateContentRequest` 输入，而不是现行 `request_id` 首段的直接来源
- 现实现层也已补齐同 helper 结论：`AntigravityExecutor.Execute` 与 `ExecuteStream` 当前都复用同一条 `buildRequest -> geminiToAntigravity` 主链；`requestType` 决策优先级则是 `req.Metadata.antigravity_request_type > opts.Metadata.{antigravity_request_type,request_type,requestType,type} > payload.{requestType,request_type,type} > image/tools/chat fallback`。因此在 2API 代码里，流式/非流式不会各自走一套独立的 request-type/request-id 生成器。
- `GetImageGeneration` 构造 helper 对象时会把 `+0x60/+0x68` 明确写成 `image_gen`，因此图像分支首段固定为 `image_gen`
- 图像分支四段的第 3/第 4 段随后会从 `getImageGenerationModelID` 选中的模型项读取：高置信度对应 `image_generation_model_ids[0]` 的 string/int32 字段
- 旧的“`getStreamingTextCompletion-range1` = request_id 纯 UUID 分支”已被纠正：`getStreamingTextCompletion` 会先 `BuildGenerateContentRequest -> encoding_json.Marshal -> StreamGenerateContent(...)`，之后才拉起 `range1`；因此 `range1` 里的 `googleuuid.NewRandom -> encodeHex(0x24)` 发生在**请求发送之后**，当前应只视为 **`ChatToolCall.id` fallback**，不再是出站 `request_id` 证据。
- `0x10209a546` 实际落在 `agent-model` 字面量内，不能再当作 `agent-<uuid>` 的静态证据

**在当前语料内仍值得追的缺口：**

- **`range1` 更上游产品语义**：标准 chat 已收紧到“非 tab-model 分支 -> `GetChatMessage.func3 -> getStreamingTextCompletion -> range1`”，BYOM 已收紧到“外部流式聊天分支 -> `GetStreamingExternalChatCompletions.func1.4 -> getStreamingTextCompletion -> range1`”。strings / RPC 命名面也支持把前者理解成**聊天面板/对话消息**入口，把后者理解成**命令/Cascade(Agent)** 入口。
- **`T07 / request_source` 的更上游赋值源**：其仓内控制流本体已闭环到 `HandleCommandOrTab -> getCompletionsForCommandOrTab -> BuildCompletionsRequest -> BuildGenerateContentRequest`，数值映射也已稳定落到 `PLAN / SUPERCOMPLETE / FAST_APPLY / TERMINAL / TAB_JUMP / CASCADE_CHAT`，fallback 则按 `CommandIntentInfo.selection` 在 `COMMAND_GENERATE / COMMAND_EDIT` 间二选一；进一步检查内置扩展 `/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/dist/extension.js` 后，当前又已命中真实 extension-side 写点：`DEFAULT`、`TERMINAL`、`SUPERCOMPLETE`、`TAB_JUMP` 都会显式写进 `HandleStreamingCommandRequest.requestSource`。剩余缺口主要变成 **更上游 UI/状态赋值源**，以及 `PLAN / FAST_APPLY / CASCADE_CHAT` 在扩展侧的具体入口。
- 本机 `Antigravity` exthost 日志与抓包模型配置现在也支持这条分层：`HandleStreamingCommand` 已出现 `tab_flash_lite_preview / tab_jump_flash_lite_preview` 容量错误，`SendUserCascadeMessage` 已出现 `MODEL_PLACEHOLDER_M26` 未知模型键；同时抓包里已见 `CHAT_MODEL_CONFIG -> MODEL_CHAT_11121`、`USE_SUPERCOMPLETE_MODEL -> MODEL_CHAT_10546`、`cascade-input-model-config -> MODEL_CHAT_23310`、`TAB_JUMP_MODEL_CONFIG -> MODEL_PLACEHOLDER_M28`。这说明上游产品入口至少已分成 **chat / supercomplete / cascade(agent) / tab-jump / tab** 几组不同模型槽位。
- 上游扩展包本体的调用层现在也已命中：`/Applications/Antigravity.app/Contents/Resources/app/out/jetskiAgent/main.js` 直接存在 `t.handleStreamingCommand(Ft, mt)`，且 `Ft = Ir(zWa, { document: Le.document, metadata: Le.metadata, editorOptions: Ir(ROa, Le.editorOptions), requestSource: Le.requestSource })`。因此 `request_source` 这条线当前已能从“Go 二进制消费链”再往前推进一层到**extension RPC builder**；剩余未解的真正最短缺口，已经变成 `Le.requestSource` 的更上游 UI/状态赋值源。
- 内置扩展 `dist/extension.js` 的静态写点目前已直接命中四类：
  - `DefaultEditorCommandSession.getCommandStream(...)` → `CommandRequestSource.DEFAULT`
  - `TerminalCommandManager.getCommandStream(...)` → `CommandRequestSource.TERMINAL`
  - `SupercompleteProvider._getSupercompleteItems(...)` → `CommandRequestSource.SUPERCOMPLETE`
  - `TabJumpProvider._getTabJumpItems(...)` → `CommandRequestSource.TAB_JUMP`
- 对应字段簇分别是：`DEFAULT` 带 `selectionStartLine / selectionEndLine / commandText / requestedModelId`，`TERMINAL` 带 `terminalCommandData / requestedModelId / parentCompletionId`，`SUPERCOMPLETE / TAB_JUMP` 都带 `diagnostics / supercompleteTriggerCondition / ignoreSupercompleteDebounce`。
- `SUPERCOMPLETE` 还存在第二条扩展侧写点：`CompletionProvider.getCompletion(...)` 在 Unleash flag **`USE_TOOL_CALL_PROVIDER`** 命中时，会提前走 `ToolCallProvider.provideToolCalls(...)`；该分支内部同样构造 `requestSource = SUPERCOMPLETE` 的 `HandleStreamingCommandRequest`。因此当前至少有两条 `SUPERCOMPLETE` request builder。
- `ToolCallProvider` 的结果侧也已拆清：它会把 `trajectory.steps[*].codeAction.actionSpec.command.replacementChunks` 折叠成 `actionSequenceCache`（按 `completionId` 键控，容量 **25**），并要求当前文档文本仍等于各 action 的 `prereq.startText` 才继续命中。最后 `targetContentToCompletion(...)` 会按 diff 与当前行的距离，在 `SUPERCOMPLETE / TAB_JUMP` 间二选一，而不是固定回到 `SUPERCOMPLETE`。
- 这条链还有两条关键运行语义：一是会在真正发请求前先查本地 `actionSequenceCache`，命中则直接本地返回；二是流式阶段先缓存去掉最后一块 replacement 的“稳定前缀序列”，最终帧再覆盖成完整序列。`incrementIfExists(completionId)` 只在用户接受 `SUPERCOMPLETE` 后推进对应 sequence 的 `currentIndex`，用于下一次触发时尝试续播后续 action。当前因此更应把 `ToolCallProvider` 理解成**远端 action plan + 本地多步续播**，而不是普通文本补全分支。
- 这里还有一条接受侧边界：若 `ToolCallProvider` 最终产出的是 `TAB_JUMP`，则接受路径只走 `tabJumpProvider.accept(...)`，不会推进 `actionSequenceCache`。因此“多步续播”这件事当前只绑定在 `ToolCallProvider -> SUPERCOMPLETE` 的结果形态上。
- 对主扩展包 `dist/extension.js` 的 `requestSource:` 写位做完穷举后，当前 **5 处** 已全部分类完：`DEFAULT x1`、`TERMINAL x1`、`SUPERCOMPLETE x2`、`TAB_JUMP x1`。现阶段未再看到第六种 `CommandRequestSource.*` 显式写点。
- 对同一 bundle 的 `.requestSource=`、`[\"requestSource\"]=`、`['requestSource']=` 搜索结果也都是 **0**。当前更稳的结论是：扩展主包里没有第二层动态覆写，`requestSource` 就是这 5 个 builder 内部写死的常量标签。
- 因而当前这条线最稳的抽象已经从“找谁写了一个数字”收紧成“找谁把用户带进了某条固定入口链”：扩展主包里真正被选择的是 **command / terminal / supercomplete / tab-jump** 哪条交互路径，而 `requestSource` 只是这条路径里被硬编码的标签。
- 但 inline completion 这支还需再补一层：`VscodeCompletionProvider -> CompletionProvider.getCompletion(...)` 本身就是一颗调度器。它会按 `textChanged` 先决定 `SUPERCOMPLETE` 的默认 trigger；若 `USE_TOOL_CALL_PROVIDER` 开启则直接改走 `ToolCallProvider`，否则会并行拉起 `supercomplete / tab-jump / quick-action` 三支候选并做 fast-result race。也就是说，这里不是“更上游组件先选定单一路径”，而是**同一 completion 树内部做并行候选编排**。
- 这几条入口的触发层也已基本分开：`DEFAULT` 来自 command popup 提交，`TERMINAL` 来自 terminal popup 提交，`SUPERCOMPLETE / TAB_JUMP` 则来自 completion provider。`TAB_JUMP` 当前还要先过 `TabPreferences.getTabToJump()`、`TAB_JUMP_ENABLED` 和 snooze 检查；`SUPERCOMPLETE` 则可选附带 `clipboardEntry` / `intellisenseSuggestions`。
- `DEFAULT / TERMINAL` 还多了一层“不是动态会话字段”的证据：`DefaultEditorCommandSession` 的重建链只保存 `popupState / diffZoneState`，`TerminalCommandManager` 只额外保留 `prevPendingCompletionId`；两边都没有单独持久化 `requestSource`。因此当前更稳的说法是：这两条路径上的 `requestSource` 是由各自 manager 的 `getCommandStream(...)` 方法隐式决定，而不是从 popup/session state 里读出来。
- `SUPERCOMPLETE / TAB_JUMP` 这边也有同向负证据：`CompletionTriggerStateManager.checkAndUpdate(...)` 产出的 `docUpdateState` 只稳定包含 `textChanged / cursorMovedLine / cursorMovedChar / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`，当前未见 `requestSource` 字段。因此 completion 路径的更稳抽象也是：**先由 trigger-state 把请求送进 completion 树，再由具体 provider 把 `requestSource` 常量写进去。**
- `range1` 的上游产品语义还可再补一条负证据：`dist/extension.js` 里当前能直接命中 `client.handleStreamingCommand(...)` 与 `client.sendUserCascadeMessage(...)`，但 `GetChatMessage` 侧仍只稳定命中到 `GetChatMessageRequestSchema` / `RecordChatPanelSessionRequestSchema` 这类 schema 字面量，未见 `.client.getChatMessage(...)` 的字符串级显式 builder。因此当前更稳的边界是：**聊天面板流更像经由 chat-panel / shared frontend 的封装层间接下沉，命令/Cascade 流则在扩展主包里直接暴露 builder。**
- 进一步地，`chat.js` / `jetskiAgent` 暴露给 UI 的稳定方法面当前是 `getConversation(...) / getCascadeTrajectory(...) / streamAgentStateUpdates(...) / sendUserCascadeMessage(...) / handleStreamingCommand(...)`，而不是 `getChatMessage(...)`。因此若继续解释 `GetChatMessage.func3 -> range1` 的产品语义，当前更稳的说法是：**它更像 conversation/trajectory 抽象层之下的 lower-level chat 流式 transport**，而不是前端直接调用的顶层 UI API。
- `SUPERCOMPLETE / TAB_JUMP` 这边也有同向负证据：`CompletionTriggerStateManager.checkAndUpdate(...)` 产出的 `docUpdateState` 只稳定包含 `textChanged / cursorMovedLine / cursorMovedChar / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`，当前未见 `requestSource` 字段。因此 completion 路径的更稳抽象也是：**先由 trigger-state 把请求送进 completion 树，再由具体 provider 把 `requestSource` 常量写进去。**
- 这两颗可选输入字段的作用域也已明确：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 flag 打开时写 `clipboardEntry / intellisenseSuggestions`；当前未见 `ToolCallProvider` 写入这两颗字段。
- 同时需区分：`_provideInlineCompletionItems(...)` 顶部也会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 下先执行一次 `ClipboardReader.readClipboard()`，但这只是本地预热；真正进请求体的是后面 builder 写入的 `clipboardEntry`。
- 这两颗可选输入字段的作用域也已明确：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 flag 打开时写 `clipboardEntry / intellisenseSuggestions`；当前未见 `ToolCallProvider` 写入这两颗字段。
- 其中 `DEFAULT / TERMINAL` 与 manifest 也已可直接对齐：分别对应 `antigravity.prioritized.command.open` 与 `antigravity.prioritized.terminalCommand.open`，两者默认共用 `ctrl+i / cmd+i`，只是 `when` 条件分别落在 `editorTextFocus` 与 `terminalFocus`。
- follow-up 命令也已能直接列出：`DEFAULT` 对应 `antigravity.command.accept / antigravity.command.reject`，`TERMINAL` 对应 `antigravity.terminalCommand.run / accept / reject`。这说明这两条 requestSource 路径在扩展侧已有完整的「打开 -> 提交 -> 接受/拒绝」命令面。
- `DEFAULT` 还存在一条编辑器 UI 入口：`InlineToolbarManager.showSelectionNudge()` 会在选区旁显示 `Edit / Chat / Hide`，其中 `Edit` 直接触发 `COMMAND_OPEN`。因此这条路径当前既有快捷键入口，也有选区 nudge 入口。
- 此外，activation 流程里当前也能直接看到 `new CommandManager(e)`、`new TerminalCommandManager(e)`，并在其后立即调用 `InlineToolbarManager.getInstance().showSelectionNudge()`。这说明 `DEFAULT / TERMINAL` 不是后置懒加载链，而是启动时就注册的核心交互链。
- `SUPERCOMPLETE / TAB_JUMP / ToolCall` 当前也可直接挂到同一 activation 主树：扩展启动时会先创建 `VscodeCompletionProvider`，再 `registerInlineCompletionItemProvider({pattern:"**"}, r)`；而其构造函数里会一次性 new 出 `SupercompleteProvider / TabJumpProvider / ToolCallProvider / CompletionTriggerStateManager`。因此这几支 completion 请求链现在更稳地应理解成**同一 inline-completion provider 树**下的并列入口。
- 再往上游追时，当前最短缺口也已缩成固定形状：`VscodeCompletionProvider` 会同时作为编辑器的 `InlineCompletionItemProvider` 和主动 `editor.action.inlineSuggest.trigger` 的触发者；`provideInlineCompletionItemsInternal(...)` 先过 ignored-file / snooze / 非单点选区 等 gating，再从 `CompletionTriggerStateManager.checkAndUpdate(...)` 取 `docUpdateState`，最后才进入 `getCompletion(...)` 分流 `supercomplete / tab-jump / quick-action / tool-call`。因此这条线若继续深挖，重点已不再是“谁写了 requestSource”，而是**编辑器触发链与短期 trigger-state**。
- `CompletionProvider` 的决策层现在也已基本拆完：先对已显示结果走 `checkRetention(...)`，再用 `AnnoyanceManager` 做导航/连续拒绝限制，然后在 `getCompletion(...)` 里按 `quick-action 10ms race -> supercomplete 10ms race -> tab-jump 10ms race -> await supercomplete -> await tab-jump / quick-action` 的顺序选首个可用候选。`TAB_JUMP` 还会在 `predictiveTrigger(...)` 里受 `*_BLOCK_*_PREDICTIVE_SUPERCOMPLETE` 这组三个 flag 的后验过滤。当前若继续追这条线，已更像在补**completion 排序/保留策略**，而不是找新的 requestSource 写点。
- 调度参数这轮也已收死：`AutocompleteSpeed.SLOW` 会把统一 debounce 固定到 **1500ms**；否则使用 Unleash `SUPERCOMPLETE_FAST_DEBOUNCE`，默认 **50ms**。`SUPERCOMPLETE_MAX_CONCURRENT_REQUESTS` 默认 **1**，超出时普通 supercomplete 会 abort 最早的一条在途请求，而 predictive supercomplete 用单独的 `predictiveAbortController`。
- `quick-action` 被放在首个 10ms race 的原因也已可直接解释：它不走语言服务 streaming，而是本地调用 `languages.getDiagnosticsWithFixes(...)`，仅在 `ENABLE_QUICK_ACTIONS` 开启、`getDisableTabToImport()` 未禁用、diagnostic 为 `Error` 且 fix 标题命中 whitelist regex 时才返回。因此这条支路本质上是**本地 code-action 快筛**，不是另一条远端 request builder。
- `QUICK_ACTION` 的显示层当前还复用 `TAB_JUMP` 的 widget 壳：`render(...)` 直接走 `showTabToJumpWidget(line,title)`，`resetRender(...)` 走 `hideTabToJumpWidget()`。所以它虽然在决策层是独立候选，但在 UI 层并没有再分出一套独立控件。
- 当前默认阈值也已固定：`AnnoyanceManager = { maxNavigationRenders:7, inlinePreventionThresholdMs:20000, inlinePreventionMaxIntentionalRejections:2, inlinePreventionMaxAutoRejections:4 }`，并允许被 Unleash 覆盖。`SUPERCOMPLETE` retention 走 `MAX_LINE_RANGE_DISTANCE=2` 的 inclusive 行窗；`QUICK_ACTION` retention 走 `|line delta| <= 3`；两者都共享 `COMPLETIONS_MAX_VALID_ACTIONS_BEFORE_DISMISS`，默认 `5`。当前未见 `TAB_JUMP` 的对称 retention 调用。
- `SUPERCOMPLETE` 还会消费 `TAB_JUMP_COMPLETION` 事件，并把 tab-jump completion 重新标成 `SupercompleteTriggerCondition.TAB_JUMP_EDIT` 进入自己的 cache。这说明这两支在扩展侧存在**共享 completion/cache 管线**，而不是完全独立的两套请求链。
- 这颗 cache 当前也已有硬规则：开启 `COMPLETION_SPEED_SUPERCOMPLETE_CACHE` 后，只保留 **45s** 内条目、容量上限 **8**；`TAB_JUMP_EDIT` 会被排在普通条目前，并在刚被淘汰且不足 **500ms** 时尝试覆盖回队首普通条目。当前应把它理解成一种**短时高优先级 cache entry**，不是普通 supercomplete 条目的同权缓存。
- `checkCache(...)` 的 triggerId 几何命中还比 retention 更窄：`supercompleteStillInRange(...)` 要求当前行落在 `min-1 .. max+1`（由 `> min-2`、`< max+2` 推出），而 `shouldRetainSupercompleteRender(...)` 还要求 `originalText -> currentText` 是纯新增、且 `currentText -> finalText` 不覆盖这些新增字符。当前因此可把 supercomplete cache 理解成：**允许用户继续沿原 completion 追加输入，但不允许模型反向踩掉这段新增**。
- `SUPERCOMPLETE -> AUTOCOMPLETE` 兼容分支也已明确：一条是 `convertSupercompleteToAutocomplete(...)` 的全量包裹转换，要求 `finalText` 前后完整包住当前文档，只取中间净新增片段；另一条是 `midStreamSupercompleteToAutocomplete(...) / improvedMidStreamSupercompleteToAutocomplete(...)` 的流中提前转换，会在 `characterDiff` 扫到光标后截取首个可接受 `INSERT` 前缀并直接产出 `AUTOCOMPLETE`。当前因此应把 `AUTOCOMPLETE` 看成 supercomplete 树里的一个**兼容输出形态**，不只是原生 autocomplete provider 的结果。
- 其中 improved mid-stream 版本比旧版更严格也更强：旧版基本是“光标落在 `UNCHANGED` 上、下一段是 `INSERT` 就发首行”；improved 版会先合并相邻 diff、要求前置 `UNCHANGED` 上下文，并允许把“首段插入 + 下一行缩进空白”一起作为可展示前缀，同时显式拒绝纯空白结果。当前若继续追这条线，剩余价值主要在更细的 UX 渲染效果，不再是 requestSource / request builder 层事实。
- 两颗相关 flag 的行为也已钉实：`MID_STREAM_AUTOCOMPLETE_IMPROVEMENTS_KILL_SWITCH` 当前是**开关名与分支方向相反**——开启时走旧版 mid-stream 转换，关闭时走 improved 版；`SUPERCOMPLETE_DONT_FILTER_MID_STREAMED` 则会在已有 mid-stream autocomplete 时放宽最终 supercomplete 的 `filterReason` 过滤。
- 前端调试 UI 的状态镜像现在也已够清楚：`TabStatusProvider` 只在 dev extension 下显示 `Idle / sync~spin / Showing {type} / No completion` 四档；`CompletionDetailedViewProvider` 会缓存 `documentInfo / completionType / completionInfo / triggerId`，并维护最多 **10** 条过滤原因。它当前主要服务于 `DEV_UPDATE_TAB_DETAILED_VIEW` 这类调试面板更新，因此若继续追这条线，更多是在补**可视化调试行为**，而不是新的请求协议事实。
- `CompletionDetailedViewProvider` 的展示粒度也已稳定：`QUICK_ACTION` 只展示 `line/title/diagnosticName`，`SUPERCOMPLETE / TAB_JUMP` 展示 request/response、diff、filterReason、latency 等细项，`AUTOCOMPLETE` 再细分成 `Converted` 与 `Midstream` 两类。这说明 dev-only UI 已足以把 completion 树当前的主要决策分支可视化出来。
- 接受侧口径现在可直接收成一句：`AUTOCOMPLETE` 主要是 trigger-state + analytics 记账；`SUPERCOMPLETE / TAB_JUMP` 会走 provider feedback；`QUICK_ACTION` 则只做本地 accept + analytics。当前未见四类 completion 共享一套统一 feedback 面。
- `SupercompleteProvider.documentCache` 也已能收成硬边界：只缓存 **长度 ≤ 20000** 的 `{uri,text}`，容量上限 **14**，按全等命中，主要用于过滤 supercomplete 本体与 converted autocomplete 的 revert。
- 这两颗可选输入字段的作用域也已明确：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 flag 打开时写 `clipboardEntry / intellisenseSuggestions`；当前未见 `ToolCallProvider` 写入这两颗字段。同时，`_provideInlineCompletionItems(...)` 顶部的 `ClipboardReader.readClipboard()` 只是本地预热，真正进请求体的是后面的 `clipboardEntry`。
- `supercompleteTriggerCondition` 的默认赋值也已补出来：`CompletionProvider.getCompletion(...)` 会按 `textChanged` 在 `TYPING / CURSOR_LINE_NAVIGATION` 之间给 `SUPERCOMPLETE` 赋值；`TAB_JUMP` 只有在 `TAB_JUMP_ON_ACCEPT_ONLY` 未拦截时，才会以 `AUTOCOMPLETE_ACCEPT` 作为主请求触发源。若该 flag 开启且没有已接受 completion，则 tab-jump 会被前置拦下；只有后续被 supercomplete cache 吸收时，才会改写成 `TAB_JUMP_EDIT`。
- 当前还能直接读出两条精确抑制条件：
  - `TAB_JUMP` 会在 `TAB_JUMP_ON_ACCEPT_ONLY && acceptedCompletion===NONE`、`acceptedCompletion===TAB_JUMP`、或 `!isCompletionAllowed(TAB_JUMP)` 时被前置跳过
  - 普通 `SUPERCOMPLETE` 则会在 `textChanged && acceptedCompletion===NONE && SUPERCOMPLETE_DISABLE_TYPING_CACHE` 时禁用 typing-cache
- `SupercompleteTriggerCondition` 全表当前也已可直接落名：`UNSPECIFIED(0) / AUTOCOMPLETE_ACCEPT(1) / CURSOR_LINE_NAVIGATION(2) / TYPING(3) / FORCED(4) / TAB_JUMP_ACCEPT(5) / SUPERCOMPLETE_ACCEPT(6) / TAB_JUMP_PREDICTIVE(7) / AUTOCOMPLETE_PREDICTIVE(8) / SUPERCOMPLETE_PREDICTIVE(9) / TAB_JUMP_EDIT(10)`。
- 这些条件背后的状态对象也已落名：扩展包里存在 `CompletionTriggerStateManager`，负责维护 `acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`。`checkAndUpdate(...)` 会先产出 `docUpdateState{textChanged,cursorMovedLine,cursorMovedChar,acceptedCompletion,lastAcceptedTriggerId,lastAcceptedOriginalTriggerId}`，然后立刻 `update()` 把内部状态清零；`acceptedLastCompletion(...)` 与 `acceptCustomCompletion()` 则分别把它写成 `AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION`。因此这组值现在应视为**扩展内短期触发状态**。
- 这组短期状态的字面量当前也已直接落名：`CompletionType = { none, autocomplete, supercomplete, tabJump, quickAction }`。其中 `originalTriggerId` 只在 tab-jump 结果对象与接受流程中显式保留，用来把当前 tab-jump 继续关联回上游 completion 触发。
- `request_source` 现在还有一条共享前端边界：内置扩展 `out/media/chat.js` 与应用侧 `app/out/jetskiAgent/main.js` 都存在同形态的 `handleStreamingCommand(Ft)` wrapper，且 `Ft` 都组入 `{ document, metadata, editorOptions, requestSource }`。因此这颗字段已经进入共享前端语言服务上下文接口；剩余缺口主要是更上游组件 state / 交互流的赋值源，而不是“是否只有某个单独窗口会传这个字段”。
- 同时，`chat.js` 还存在一条并行 **chat-panel action** 支路：`OpenConversationPicker` 被映射到 `antigravity.openConversationPicker`，并标成 `DetectedByAntigravityIdeRunByChatClient`；这类动作走 `sendActionToChatPanel(...)` / action bus，而不是 `HandleStreamingCommandRequest.requestSource`。因此当前“命令/Cascade(Agent)”家族至少已经能拆成 **requestSource 请求链** 与 **chat-panel action 链** 两支。
- 这条 action 链在前端本地还带一层状态处理：`chat.js` 里已能看到 `Jtt("sendActionToChatPanel", ...)` 订阅 `startNewConversation / pollMcpServerStates / updateStateForCascadeFilesWithInIdeDiffs`，以及处理 `setCascadeId` 的 conversation state reducer。也就是说，它不仅仅是“转发动作”，还会直接驱动 chat-panel 的本地会话状态。
- `explainAndFixProblem` 这类动作也已能落成具体支路：当前 `chat.js` 会把它转成 `_e/sendMessage(...)`，必要时先 `startCascade()` 获取新 `cascadeId`，再带 `items / media / artifactComments / fileDiffComments / cascadeConfig / clientType / agentScriptItem` 送出。因此这组动作目前更像 **chat action + cascade conversation** 家族，不适合继续硬往 `requestSource` 显式写点上对齐。
- `plan / planner` 这组前端状态也已能继续落名：`chat.js` 当前存在 `cascadeConfigProvider`（局部函数 `wTe`），会基于 `cascadeModelConfigData`、`customModelsState`、`requestedModel`、`conversationalPlannerMode`、`planningModeEnabled`、`cascadeMixinType` 等状态生成 `activeConfig = Be`；而 `_e/sendMessage` 会把 `cascadeConfig: Be` 原样送出。因此现阶段更稳的解释是：**plan / conversational planner / custom-model override** 主要属于 `cascadeConfigProvider -> sendMessage` 这条 conversation 配置链，而不是 `requestSource` 枚举链。
- `planningModeEnabled` 还可继续落成两层：前端有一颗 `Planning / Fast` 下拉（`zwe`），显式把 `"Planning"` 切成 `fz.ON`、`"Fast"` 切成 `fz.OFF`；而发送消息前的 `CASCADE_MESSAGE_SENT` 埋点又会带 `planning_mode_enabled: "true" / "false"`。这说明它是前端 conversation 配置链里的显式 UI/埋点语义位。
- 与之并列的前端配置控件还有 `Mixin` 选择器（`tTe()`）：当前可选 `conversational / google / custom` 三档，通过 `setCascadeMixinType / setCustomAgentConfigPath` 驱动 `cascadeMixinTypeProvider / customAgentConfigPathProvider`，且仅在 `custom` 档时额外拉取 `getAllCustomAgentConfigs()`。这说明 `planner mode` 与 `mixin/custom-agent-config` 在前端是两颗独立状态。
- 组件树里也能看到这两条状态的分工：输入框组件（`tFe / rFe / mot / kFe`）消费 `planningMode / setPlanningMode / currentModelConfig`，而 `tTe()` 单独管理 `Mixin / custom-agent-config`。因此这两条 conversation 配置状态当前在 UI 层就是并列的，而不是一颗总开关。
- 另外，本机应用包的静态计数也支持这条分层：`out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都只出现 **2** 处 `handleStreamingCommand` 与 **1** 处 `requestSource:`，而 `dist/extension.js` 则有 **5** 处对应显式构造位。当前更稳的结论是：前两者主要是**共享前端上下文接口层**，真正的显式 request builder 仍主要集中在扩展主包 `dist/extension.js`。
- 再补一条字段级负证据：`out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都**零命中** `commandText: / requestedModelId: / selectionStartLine: / terminalCommandData:` 这些同级显式构造字段；它们只命中 `.requestSource` 读取与 `requestSource:` 透传。这说明共享前端层目前更像**消费并转发一个已带 `requestSource` 的参数对象**。
- 继续做 consumer 级搜索后，这条边界还能再收紧：`chat.js / jetskiAgent` 当前各自只保留 1 处 `handleStreamingCommand:` Provider 导出与 1 处 wrapper 内部调用，**零命中** `e8()/nf()` 解构或 `e8().handleStreamingCommand(...)` 直调。因此这两层目前更像**暴露共享上下文接口**，而不是本层内实际完成 `requestSource` 参数对象组装的终端调用点。
- 这条结论在两份 bundle 上当前还是严格对称的：`chat.js` 与 `jetskiAgent/main.js` 都表现为 `handleStreamingCommand=2 / export=1 / wrapperCall=1 / requestSourceRead=1 / requestSourceWrite=1 / directConsumer=0 / destructureConsumer=0`。因此它们更像共享语言服务接口在不同前端宿主里的同构封装。
- 进一步做 AST 级搜索后，这条边界可以写得更硬：两份 bundle 当前都**零命中** `e8()/nf()` 的 `handleStreamingCommand` 解构消费，也**零命中** `e8().handleStreamingCommand(...)` / `nf().handleStreamingCommand(...)` 直调。这支持把共享前端层理解成“只暴露接口、不在本层继续消费”的同构封装。
- 相对地，`CASCADE_CHAT` 当前在扩展侧走的是 **`SendUserCascadeMessageRequest`** 独立 RPC，而不是 `HandleStreamingCommandRequest.requestSource`；其 `cascadeConfig.plannerConfig` 当前已可见 `planModel = 1008`，并可附带 `requestedModel(model|alias)` 与 `plannerTypeConfig.conversational.agenticMode`。`PLAN / FAST_APPLY` 在现有扩展 bundle 里还没命中同级显式写点。
- 其中 `FAST_APPLY` 还能再补一条边界：当前扩展 bundle 里已能直接看到 `ChatIntentType.CHAT_INTENT_FAST_APPLY = 12` 与 `ContextUseCase.FAST_APPLY = 8`，但仍未命中 `CommandRequestSource.FAST_APPLY` 的显式写点。因此它目前更像 **chat-intent / context-use-case 家族**，不是已闭环到 `HandleStreamingCommandRequest.requestSource` 的入口。
- 对本机应用包进一步做字符串扫描后，`dist/extension.js` 与 `out/jetskiAgent/main.js` 中 `CommandRequestSource.PLAN`、`CommandRequestSource.FAST_APPLY` 目前也都是 **0 命中**；因此这两条入口在当前可见 extension 语料里仍未落成同级显式写点。
- 本机持久化状态也给出了上游 extension 的命名空间证据：`~/Library/Application Support/Antigravity/User/globalStorage/state.vscdb` 当前存在键 `google.antigravity -> {"codeium.installationId":"..."}`，而 exthost 日志路径也落在 `.../exthost/google.antigravity/Antigravity.log`。因此“仓外原始写点在 `google.antigravity` 扩展侧”这层判断，现在已有**日志路径 + globalStorage namespace** 的双重本机证据。
- 进一步查过本机常见扩展缓存路径（`~/Library/Application Support/Antigravity/CachedExtensionVSIXs`、`~/Library/Application Support/app.ls/ExtensionCache`、`~/Library/Application Support/Cursor/CachedExtensionVSIXs` 等）后，当前也**没有**发现可直接解包的 `google.antigravity` / `codeium` 上游源码产物；因此这条线若继续向前推进，仍更像要转到仓外 extension 包本体或运行中的上游客户端。

## 已逼近当前语料上限、应转入仓外/运行时验证的项

- `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM (0x146)` 的外部短 model ID / UI 名称：当前在本地 registry、抓包模型表与二进制字符串交叉后仍无显式短名，继续在本语料内追的收益已明显下降。
- `provider_assigned_message_id(+0xf8)` 的标准 chat 显式 producer：当前标准 chat remote/local、transport 入口层、outer/local closure 面都已排空；tab-model 只剩第一条完整 `TabChatResponse.response` 的隐式带入可能。若还要继续，优先级应转到运行时 JSON / 上游服务返回验证。
- `CortexStepSource / CortexRequestSource` 这条线到这一轮也已经基本收口：当前已能静态确认  
  - `CortexStepSource = { MODEL(2), USER_EXPLICIT(4), SYSTEM(5), SYSTEM_SDK(6) }` 的活跃写点  
  - `CortexRequestSource = CASCADE(1)` 的正向写点（`UserImplicitTrajectoryWrapper.AddOrUpdateCascadeStep`）  
  - pre-hook 线只稳定改 `modified_tool_call(+0x48)` 与 `ChatToolCall.arguments_json`，且 `injectSteps` 只产出 `SYSTEM_SDK(6)`  
  - `TrajectoryChatJudgeConverter.StepToJudgeString` 当前只消费 `SYSTEM(5)` 黑名单  
  因此当前更稳的总括是：**`CortexStepSource` 在现有二进制里主要表现为 provenance/记录标签，而不是被广泛消费的运行时分流开关。`USER_IMPLICIT(3)` 仍是“枚举已知、活跃写点未见”的保守缺口。**
- 这也意味着：若后续还要继续追 `USER_IMPLICIT(3)`，优先级已经明显下降；除非能在 trajectory 对象复制链或更上游消息来源链上拿到新的正证据，否则不宜再在 pre-hook / injected-step 这条线投入过多时间。
- 若 `agent-<uuid>` 仍成立，也只能继续从其他静态路径或运行侧观测补证据

### T09 `GetStopPatternsForModel` 的精确返回值 —— 已解决

已通过 Ghidra 拿到各 templater 返回 slice 的常量地址，并直接从二进制提取了对应字节：

- CHATML (3) → `["<|im_end|>", "<|im_start|>"]`
- LLAMA_3 (2) → `[]`
- CHAT_TRANSCRIPT (4) → `[]`
- DEEPSEEK_V2/V3 (5/6) → `["<｜end▁of▁sentence｜>"]`

所以这项已经不需要抓包兜底；剩余只有 `LLAMA_2/UNSPECIFIED` 特例路径是否还存在额外 templater 分支。

### T10 `GenerateChatRequest` field 2-13 struct tags —— 已解决

已通过 `cloudcode.proto` raw descriptor 直接解析出 `GenerateChatRequest` 真值：

- `request_id = 2`
- `user_message = 3`
- `history = 4`
- `ide_context = 5`
- `metadata = 6`
- `enable_prompt_enhancement = 7`
- `yield_info = 8`
- `yielded_user_input = 9`
- `retry_details = 10`
- `function_declarations = 11`
- `include_thinking_summaries = 12`
- `tier_id = 13`
- `model_config_id = 14`
- `user_prompt_id = 15`

因此旧文档里 `field 10-13 = model_id / request_type / user_context / conversation_id` 的类比推测应全部删除。

---

## 3. 现有静态结果确实不够，才需要外部验证

### T02 `X-Goog-Api-Client` 的精确 `gccl` 版本号

这项的表述需要改成“**主链归属问题**”，而不再只是“版本抓不出来”。

**新增静态结论：**

- `codeassistclient.(*CodeAssistClient).setHeaders` 已进一步精确到：用格式串 `%s/%s %s/%s` 组出 `User-Agent: antigravity/<metadata_version> darwin/arm64`，仅在 POST 分支补 `Content-Type: application/json`，然后把 header map 交给 AuthProvider 虚表 `+0x48`；函数体内仍看不到 `x-goog-api-client` key
- `x-goog-api-client` key 的 xref 没有进入 `codeassistclient.setHeaders`；当前落到的是 `gensupport.SetHeaders` / `gax.insertMetadata` / `cloud.google.com/go/bigquery` 等通用 Google 库路径
- 新一轮 `otool -tvV` direct-call 反查还补了条更硬的负证据：`gax.XGoogHeader` (`0x100fe2280`) 当前只命中 **1** 个直接 `bl` caller（位于 `0x10105d18c`，且不在 `0x1014e****` 的 CodeAssist 主链地址段），因此“`generateContent` / `streamGenerateContent` 主路径自己直接组 `gl-go/%s gccl/%s`”这一说法应继续降级
- 已能静态提取出两个精确版本：`gdcl/0.261.0`（`gensupport`）与 `gccl/1.72.0`（`bigquery.init`）
- `gccl-invocation-id/%s gccl-attempt-count/%d` xref 在 `gensupport.(*ResumableUpload).doUploadRequest`
- 当前实现与测试也补了一条同向边界：`sdk/api/handlers.requestExecutionHeaders(...)` 只会提取 `Anthropic-Beta / Anthropic-Version`，不会把入站 `X-Goog-Api-Client` 透传给 executor；而 2026-03-12 live 也进一步表明，核心链当前不能再视作会默认发送 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id`。

因此 T02 现在更准确的判断应是：

- **若只为模拟当前 CodeAssist 主链**：先不要再硬编码 `gl-go/%s gccl/%s`
- **若要模拟二进制里确实存在的通用 Google Cloud 头**：当前静态精确值可用 `gccl/1.72.0` / `gdcl/0.261.0`
- **真正剩下的问题**：`generateContent` / `streamGenerateContent` 主路径到底会不会额外经过某条 `x-goog-api-client` 发送链路

### T11 / T12 / T14

这三项本质上是**运行时可接受性测试**，不是结构恢复问题：

- T11：`enabledCreditTypes=[3]` 是否被接受
- T12：内层 `endpoint/labels/model_armor` 等字段改动后的服务端行为
- T14：UA 版本不一致时服务端是否宽容

这类问题即使把二进制看得再透，也只能得到“客户端通常怎么发”，**无法替代服务端验收结果**。所以它们保留 API 实测路线是合理的。

---

## 4. 对 `todolist.csv` 的实际重排建议

### 应从“抓包优先”改成“反编译已基本确认”

- T01
- T04
- T05
- T13
- T15（至少对“不重试的主路径”已足够）

### 应从“抓包优先”改成“继续做定点逆向”

- T03
- T07

### 仍保留外部验证 / API 实测

- T02（精确 `gccl` 版本）
- T11
- T12
- T14

---

## 5. 最重要的修正原则

后续再写文档时，建议把每个结论严格分成三层：

1. **直接证据**：函数体、proto tag、descriptor、格式字符串、控制流
2. **高可信推导**：由调用链唯一约束出来的结果
3. **仅工程假设**：2API 可工作，但二进制没有直接证据

这样可以避免把“实现上可用”误写成“反编译已确认”，也能避免把本来还能继续做的静态分析任务，过早推给抓包。
