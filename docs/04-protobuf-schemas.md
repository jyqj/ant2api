# Protobuf 消息定义

本文档汇总了 Antigravity 逆向工程中提取的所有 protobuf 消息定义。

---

## 1. 公共消息

### 1.1 exa.codeium_common_pb.Metadata

**每个 API 请求必带。** 从 Go getter 方法 + extension.js `create()` 调用完整还原：

| 字段名 | 来源 | 说明 | 风控等级 |
|--------|------|------|---------|
| `ide_name` | `EXTENSION_METADATA.ideName` | IDE 名称 | 高 |
| `ide_version` | `EXTENSION_METADATA.ideVersion` | IDE 版本号 | 高 |
| `extension_name` | = `ide_name` | 扩展名称（extension.js 中两者相同） | 高 |
| `extension_version` | LS 端补充 | 扩展版本 | 高 |
| `extension_path` | `context.extensionPath` | 扩展安装路径 | 中 |
| `locale` | `vscode.env.language` | 语言 | 低 |
| `os` | LS 端检测 | "mac" / "darwin" / "linux" / "windows" | 高 |
| `hardware` | LS 端检测 | "arm64" 等 | 高 |
| `session_id` | LS 端生成 | 会话 ID | 高 |
| `device_fingerprint` | UUID v4 (= installationId) | **风控核心** | **致命** |
| `user_tier_id` | loadCodeAssist 响应动态更新 | 用户层级 | 中 |
| `ls_timestamp` | LS 端时间戳 | language_server 时间 | 中 |
| `trigger_id` | 每次调用传入 | 触发器 ID | 低 |
| `id` | 未知 | 可能是请求 ID | 低 |
| `api_key` | OAuth token / API key | 认证凭证 | 致命 |
| `disable_telemetry` | userStatus.disableTelemetry | 遥测开关 | 高 |
| `user_tags` | 动态设置 | 用户标签 | 低 |
| `region_code` | 动态设置 | 区域代码 | 中 |

`Metadata` 还显式包含 `ip_address`、`antigravity_version`、`auth_source`、`user_id`、`user_agent`、`url`、`plan_name`、`ide_type`、`force_team_id`、`request_id`、`user_jwt`、`source_address`。已闭环较强的是 `session_id / device_fingerprint / user_agent / request_id`；其余字段只确认存在，赋值来源未闭环。

### 1.2 ClientMetadata

由 `buildClientMetadata()` (0x1014f05f0) 构建，附加到所有 Google 后端请求。

| Field # | 字段 | 类型 | 值 |
|---------|------|------|-----|
| 1 | ide_type | enum | **9 = ANTIGRAVITY** |
| 2 | ide_version | string | 如 "1.20.5" |
| 3 | plugin_version | string | 扩展版本号 |
| 4 | platform | enum | 1-5（见下表） |
| 5 | update_channel | string | 未在 buildClientMetadata 中设置 |
| 6 | duet_project | string | 未在 buildClientMetadata 中设置 |
| 7 | plugin_type | enum | 未在 buildClientMetadata 中设置 |
| 8 | ide_name | string | 未在 buildClientMetadata 中设置 |

**IdeType 枚举：**
```
 0 = IDE_UNSPECIFIED
 1 = VSCODE
 2 = INTELLIJ
 3 = VSCODE_CLOUD_WORKSTATION
 4 = INTELLIJ_CLOUD_WORKSTATION
 5 = CLOUD_SHELL
 6 = CIDER
 7 = CLOUD_RUN
 8 = ANDROID_STUDIO
 9 = ANTIGRAVITY          ← Go 二进制硬编码此值
10 = JETSKI
11 = COLAB
12 = FIREBASE
13 = CHROME_DEVTOOLS
14 = GEMINI_CLI
```

**Platform 枚举：**

| 值 | 名称 | OS | Arch |
|----|------|-----|------|
| 0 | PLATFORM_UNSPECIFIED | - | - |
| 1 | DARWIN_AMD64 | mac/darwin | 非 arm64 |
| 2 | DARWIN_ARM64 | mac/darwin | arm64 |
| 3 | LINUX_AMD64 | linux | 非 arm64 |
| 4 | LINUX_ARM64 | linux | arm64 |
| 5 | WINDOWS_AMD64 | windows | - |

### 1.3 RequestMetadata — Google 审计 Proto（后端记录）

```protobuf
message RequestMetadata {
  string caller_ip = 1;
  string caller_supplied_user_agent = 2;  // 第三层 UA 验证
  string caller_network = 3;
  string caller_location = 4;             // GOOGLE_INTERNAL
  string caller_region_code = 5;          // GOOGLE_INTERNAL
  string caller_internal_gce_vnid = 6;    // GOOGLE_INTERNAL
}
```

后端记录 `caller_ip` + `caller_supplied_user_agent`，实现 IP 关联 + 三层 UA 交叉验证。

### 1.4 UserContext

```protobuf
message UserContext {
  repeated PreviousSuggestion previous_suggestions = 1;
  fixed32 user_acceptance_rate = 2;    // float, 正常范围 0.25-0.65
  repeated RecentChange recent_changes = 3;
  int64 current_time_millis = 5;
  int32 previous_suggestion_count = 6;
}

message PreviousSuggestion {
  fixed32 model_score = 1;
  fixed32 classifier_score = 2;
  fixed32 acceptance_fraction = 3;
  int32 suggestion_length = 4;
  int64 suggestion_shown_time_millis = 5;
  int64 suggestion_resolved_time_millis = 6;
}

message RecentChange {
  int64 change_time_millis = 1;
}
```

### 1.5 IDEContext

```protobuf
message IDEContext {
  bytes current_file = 1;
  repeated bytes other_files = 2;
  repeated bytes rules = 3;
  bytes workspace_structure = 4;
  repeated bytes remote_repositories = 5;
  bytes editable_region = 6;
  repeated bytes recent_user_actions = 7;
}
```

### 1.6 UserStatus

```protobuf
message UserStatus {
  // ... 基础字段 ...
  bool has_fingerprint_set = 30;       // 服务端是否已记录 fingerprint
  bool has_used_antigravity = 31;      // 是否使用过 Antigravity
  bool accepted_latest_terms_of_service = 34;
  bool user_data_collection_force_disabled = 37;
  // 其他字段: pro, name, email, team_id, plan_status, g1_tier, user_tier 等
}
```

---

## 2. 内容生成

### 2.1 v1internal.GenerateContentRequest — 包装请求（精确 field numbers）

Google 的 v1internal API 使用**包装请求**结构，内部嵌套 `aiplatform.master.GenerateContentRequest`：

```protobuf
// google.internal.cloud.code.v1internal.GenerateContentRequest
message GenerateContentRequest {
  string project = 1;                    // = cloudaicompanion_project
  string request_id = 2;                 // 请求唯一 ID
  GenerateContentRequest request = 3;    // 嵌套的 aiplatform.master 请求体
  string model = 4;                      // 模型名称（顶层）
  string user_prompt_id = 5;             // 用户 prompt ID
  string user_agent = 6;                 // proto 层 UA（三层 UA 验证）
  RequestType request_type = 7;          // 请求类型枚举（如 ChatMessageRequestType）
  repeated Credits.CreditType enabled_credit_types = 8;  // 启用的信用类型
}
```

> **live 边界：** 上面是二进制/schema 级字段面，不等于当前 1.20.5 的真实请求体。2026-03-12 live `streamGenerateContent` 请求体只有 6 个顶层键：
> `model / project / request / requestId / requestType / userAgent`
>
> 因此：
> - `user_prompt_id` 当前只保留为 schema 字段，live 未观察到
> - `enabled_credit_types` 当前只保留为 schema 字段，live 未观察到

`enabled_credit_types` (field 8) 是 `repeated enum Credits_CreditType`，用于指定本次请求可使用的信用类型；但当前 1.20.5 live 请求体未出现该字段。

**request_id 纠偏：**
- 当前 1.20.5 live 里，首段直接等于 `requestType`
- `StreamGenerateContent` 对 `model(+0x30/+0x38)` 的读取与 `DAT_108eb3ed0` 归一化逻辑，只保留为静态 builder/internal 线索
- 不能再据此推导“当前官方 live 的 request_id 首段 = model name”

`CreditType` 不按 protojson 默认枚举字符串序列化处理。若未来某条非当前 live 分支确实发送该字段，值应是整数数组 `[1]` 或 `[1,2]`，而不是 `CREDIT_TYPE_PROMPT` 这类字符串枚举名。

### 2.2 aiplatform.master.GenerateContentRequest — 内层请求（精确 field numbers）

内层 `aiplatform.master.GenerateContentRequest` 当前没有 live 抓包，只保留以下断言：
- `model` (field 5) 与外层 v1internal `model` 一样使用短 model ID，不使用完整 resource path。`0x146 = MODEL_GOOGLE_GEMINI_INTERNAL_BYOM` 是窄 BYOM 特例；`LLAMA_WITH_SPECIAL` 不是可直接复用的外部 short model ID。
- `endpoint` (field 1) 未见前端显式写入；当前唯一稳定命中的 `endpoint` 语义是启动参数 `--cloud_code_endpoint`。
- `labels` (field 10) 到 `global_endpoint_*` (field 15) 在前端 bundle 中精确键名零命中，按未显式设置处理。
- `tool_config` (field 7) 的稳定命中落在 `jetskiAgent` 的 `plannerConfig.toolConfig` / trajectory state 解析链，不构成顶层请求 builder 证据。
- `contents / system_instruction / generation_config` 的前端顶层构造证据未闭环；`systemInstruction / generationConfig / safetySettings / cachedContent` 在前端 bundle 中继续零命中。

```protobuf
// google.cloud.aiplatform.master.GenerateContentRequest
message GenerateContentRequest {
  string endpoint = 1;                     // 资源名称 — 🟡 客户端是否设置未知
  repeated Content contents = 2;           // 消息内容列表
  repeated SafetySetting safety_settings = 3;
  GenerationConfig generation_config = 4;
  string model = 5;                        // 🟡 2API 使用短名称可工作；“完整 resource path” 当前无正证据，剩余只在极少数 BYOM override/省略特例
  repeated Tool tools = 6;
  ToolConfig tool_config = 7;              // 🟡 前端命中的 `toolConfig` 现主要落在 planner/cascade 状态解析，不构成顶层请求写点正证据
  Content system_instruction = 8;          // 系统指令
  string cached_content = 9;               // 🟡 前端 bundle 精确键名零命中；当前未见显式设置
  map<string, string> labels = 10;         // 🟡 前端 bundle 精确键名零命中；当前未见显式设置
  ModelArmorConfig model_armor_config = 11; // 🟡 前端 bundle 精确键名零命中；当前未见显式设置
  string service_account = 12;             // 🟡 前端 bundle 精确键名零命中；当前未见显式设置
  string session_id = 13;                  // FNV-1a 哈希会话 ID；前端 bundle 现有 `sessionId` 命中主要落在 diff-session / Unleash context，不构成此顶层请求键的正证据
  string uniserve_endpoint_override = 14;  // 🟡 前端 bundle 精确键名零命中；客户端当前更像不设置
  string global_endpoint_target_location_hint_testing_only = 15; // 🟡 前端 bundle 精确键名零命中；客户端当前更像不设置
}
```

当前仓内 `antigravity2api/internal/interfaces/client_models.go:115` 的 `GenerateContentRequest` 只显式暴露 `systemInstruction / contents / tools / generationConfig` 这组最小字段面；其余可选字段按 schema 能力位处理。
前端 bundle 中的 `sessionId` 命中主要落在 diff-session、Unleash context 与第三方 HTTP/TLS 库字段，不构成 `GenerateContentRequest.session_id` 顶层 builder 证据；`session_id` 按 LS/请求层生成处理。

### 2.3 GenerateContentRequest（Ghidra BuildGenerateContentRequest 简化版）

```protobuf
message GenerateContentRequest {
  string model = ...;
  repeated Content contents = ...;
  GenerationConfig generation_config = ...;
  repeated SafetySetting safety_settings = ...;
  repeated Tool tools = ...;
  ToolConfig tool_config = ...;
  Content system_instruction = ...;
  string cached_content = ...;
  string session_id = ...;
}
```

Agent 模型（type=24）有特殊参数限制：temperature/top_p/top_k 有上限，candidate_count 最大 2，stop_sequences 最多 5。FunctionDeclarations 最多 128 个。

### 2.4 消息类型路由（BuildGenerateContentRequest 深度分析）

BuildGenerateContentRequest 核心循环根据 `sVar1 = *(sdword *)(msg + 0x18)` 分发消息：

| `sVar1` | 消息类型 | 处理 | role |
|---------|---------|------|------|
| 1 | User Message | `processUserMessage()` | `"user"` (4B) |
| 2 | Model Response | 内联处理（base64 解码 thought + text + toolCalls） | `"model"` (5B) |
| 4 | Tool Response | `processToolMessage()` | **Agent 模式=`"user"`** / 其他=`"model"` |

**Agent 模式 tool_response role 关键差异：**
```c
if (sVar1 != 0x1a) {       // 非 Agent 模式
    role = "model";          // 5 bytes
} else {                    // Agent 模式 (0x1a = 26)
    role = "user";           // 4 bytes ← 2API 必须匹配！
}
```

**Model Response (sVar1==2) 含 base64 思考签名解码：**
- `encoding/base64.DecodeString(msg.encoded_thought)`
- 失败返回 `"failed to decode thought signature"`

**注意：** `protojson.Marshal` 使用 **lowerCamelCase** 序列化这些字段。因此 JSON 中 `role` 值为 `"user"` 或 `"model"`，但字段名如 `generationConfig`、`systemInstruction` 等。

### 2.5 GenerationConfig — 完整字段定义（精确 field numbers）

```protobuf
// google.cloud.aiplatform.master.GenerationConfig
message GenerationConfig {
  optional float temperature = 1;
  optional float top_p = 2;
  // field 3 未使用
  optional int32 candidate_count = 4;
  optional int32 max_output_tokens = 5;
  repeated string stop_sequences = 6;
  optional int32 logprobs = 7;
  optional float presence_penalty = 8;
  optional float frequency_penalty = 9;
  // field 10-11 未使用
  optional int32 seed = 12;
  string response_mime_type = 13;
  ResponseStyle response_style = 14;     // enum
  // field 15 未使用
  optional Schema response_schema = 16;
  optional RoutingConfig routing_config = 17;
  optional bool response_logprobs = 18;
  optional float min_p = 19;              // GOOGLE_INTERNAL
  optional bool audio_timestamp = 20;
  repeated Modality response_modalities = 21;  // enum
  optional MediaResolution media_resolution = 22;
  optional SpeechConfig speech_config = 23;
  optional ContextConfig context_config = 24;
  ThinkingConfig thinking_config = 25;
  // field 26 未使用
  ModelConfig model_config = 27;          // v1beta1,ui,internal
}
```

### 2.6 GenerationConfig（扩展字段版）

```protobuf
message GenerationConfig {
  repeated string stop_sequences = ?;
  int32 candidate_count = ?;
  int32 max_output_tokens = ?;     // 默认 1683 (0x693)
  float temperature = ?;
  float top_p = ?;
  float top_k = ?;
  bool response_logprobs = ?;
  int32 logprobs = ?;
  repeated Modality response_modalities = 29;
  MediaResolution media_resolution = ?;
  SpeechConfig speech_config = ?;
  bool audio_timestamp = ?;
  RoutingConfig routing_config = ?;
  ResponseStyle response_style = ?;
  ContextConfig context_config = ?;
  ThinkingConfig thinking_config = ?;
  ModelConfig model_config = ?;    // v1beta1,ui,internal
  float min_p = ?;                 // GOOGLE_INTERNAL
  string model_name = ?;
}
```

### 2.7 ThinkingConfig（嵌套消息）

```protobuf
message ThinkingConfig {
  bool supports_thinking = ?;
  int32 thinking_budget = ?;
  int32 min_thinking_budget = ?;
  bool recommended = ?;
  int32 max_tokens = ?;
  int32 max_output_tokens = ?;
}
```

### 2.8 FunctionCallingConfig

```protobuf
message FunctionCallingConfig {
  Mode mode = ?;
  repeated string allowed_function_names = ?;
  AllowedFunctionNames parallel_function_call_config = ?;  // FC_PARALLEL
}
```

### 2.9 UsageMetadata

```protobuf
message UsageMetadata {
  int32 prompt_token_count = ?;
  int32 candidates_token_count = ?;
  int32 total_token_count = ?;
  int32 tool_use_prompt_token_count = ?;
  int32 thoughts_token_count = ?;
  int32 cached_content_token_count = ?;
  PromptTokensDetails prompt_tokens_details = ?;
}
```

---

## 3. 遥测与指标

### 3.1 RecordAnalyticsEventRequest（exa.language_server_pb — 完整 proto 还原）

```protobuf
// exa.language_server_pb.RecordAnalyticsEventRequest
message RecordAnalyticsEventRequest {
  string event_name = 1;                       // 事件名
  Metadata metadata = 2;                       // 公共 Metadata
  map<string, string> extra = 3;               // 额外键值对
  map<string, int32> experiments = 4;          // 实验标志
}
```

### 3.2 RecordAnalyticsEventRequest（扩展字段版 — 来自 Section 9.5）

> **⚠️ 注意**: 此定义与 3.1 在 `extra`/`experiments` 的 field number 上存在冲突（3.1: extra=3, experiments=4；此处: extra=2, experiments=3）。两者可能来自不同版本或不同 proto 包。以 3.1（含 Metadata=2）为基准，此处的额外字段仅供参考。

```protobuf
message RecordAnalyticsEventRequest {
  string event_name = 1;
  map<string, string> extra = 2;       // ⚠️ 与 3.1 的 field 3 冲突
  map<string, string> experiments = 3; // ⚠️ 与 3.1 的 field 4 冲突
  Metadata metadata = ...;
  string installation_id = ...;
  string ide_name = ...;
  string os = ...;
  string codeium_version = ...;
  string ide_version = ...;
  int64 duration_ms = ...;
  string plan_tier = ...;
  string device_fingerprint = ...;   // 独立于 Metadata 中的 fingerprint
  IdeType ide_type = ...;
}
```

### 3.3 RecordCodeAssistMetricsRequest

> **修正**: 这一组 schema 已从 `metrics.proto` 原始 `FileDescriptorProto` 直接解析确认。旧文档里“顶层 oneof metric / completion_id / rpc_latency_ms / metric_metadata 属于 InlineCompletionOffered”的说法均不成立。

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

message InlineCompletionAccepted {
  string trace_id = 1;
  float score = 2;
  int64 response_size = 3;
  int64 response_lines = 4;
  string language = 5;
  CompletionMethod completion_method = 6;
  optional int64 partial_accepted_characters = 7;
  optional int64 partial_accepted_lines = 8;
  ActionStatus status = 9;
  optional int64 accepted_comment_lines = 10;
  int64 response_accepted_index = 11;
}

message ConversationOffered {
  int64 citation_count = 1;
  bool included_code = 2;
  ActionStatus status = 3;
  string trace_id = 4;
  StreamingLatency streaming_latency = 5;
  bool is_agentic = 6;
  InitiationMethod initiation_method = 7;
  string trajectory_id = 8;
  optional string language = 9;
}

enum CompletionMode {
  UNKNOWN = 0;
  LANGUAGE_CLIENT = 1;
  TYPEOVER = 2;
  TYPEOVER_NEWLINE = 3;
  TRANSFORM_CODE = 4;
}

enum CompletionMethod {
  COMPLETION_METHOD_UNKNOWN = 0;
  COMPLETION_METHOD_GENERATE_CODE = 1;
  COMPLETION_METHOD_COMPLETE_CODE = 2;
  COMPLETION_METHOD_TRANSFORM_CODE = 3;
  COMPLETION_METHOD_AUTOMATIC_GENERATION = 4;
}
```

> **live 边界：** 上面的 oneof schema 是真实存在的，但**当前 1.20.5 live 行为并没有把这三种 event 当作同等活跃选项**。

`buildAntigravityMetricsPayload(...)` 的**schema/旧逻辑**分成两支：
- 静态/旧逻辑：`requestType ∈ {chat, plan}` → 顶层 `conversationOffered { traceId }`
- 静态/旧逻辑：其余请求类型 → 顶层 `inlineCompletionOffered { traceId, completionId, rpcLatencyMs, completionMethod, completionMode, md? }`
- **当前 2026-03-12 live 行为：** 57 条 `recordCodeAssistMetrics` 全部发送 `conversationOffered`；`initiationMethod` 分别为 `TAB / AGENT / <missing=checkpoint>`，未抓到 `inlineCompletionOffered/Accepted`
- **因此当前 faithful 2API 不应按上面的静态分流去实现 Tab metrics**；Tab/Agent/Checkpoint 当前都应优先对齐 `conversationOffered`

实际发送统一走 `fetchAntigravityCorePOST(..., /v1internal:recordCodeAssistMetrics, ...)`：
- 方法 `POST`
- `Content-Type: application/json`
- 当前 live 样本只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`
- 不带 `X-Goog-Api-Client`

### 3.4 RecordCompletionsRequest（analytics_pb）

```protobuf
message RecordCompletionsRequest {
  Metadata metadata = 1;
  repeated CompletionWithLatencyInfo completions_with_latency_info = 2;  // legacy
  string prompt_id = 3;
  int32 prompt_length = 4;
  string provider_source = 5;
  string relative_path = 6;
  string repository = 7;
  string model_tag = 8;
  int64 timestamp = 9;
}

message BatchRecordCompletionsRequest {
  repeated RecordCompletionsRequest completions = 1;
}
```

### 3.5 RecordClientEventRequest — CloudCode 事件上报

```protobuf
message RecordClientEventRequest {
  string project = 1;     // = cloudaicompanion_project
  IdeType ide_type = 2;   // 必须设为 9 (ANTIGRAVITY)
  CodeAssistMetric metric = 3;  // 实际指标数据
}
```

RecordClientEvent 在 CloudCode 服务上的请求同时携带 `project` 和 `ide_type`，后端可以校验两者与其他请求的一致性。

`recordAntigravityClientEventIfDue(...)` 统一走 `POST /v1internal:recordClientEvent`：
- payload 固定为 `project + ideType = ANTIGRAVITY + metric = { eventType }`
- 请求头暂按当前 core/control-plane live 收口理解为 `Authorization / Content-Type / User-Agent / Accept-Encoding`
- 不带 `X-Goog-Api-Client`
- 同一 `eventType` 受本地 `minInterval` debounce，默认窗口 **5 分钟**

### 3.6 RecordCascadeUsageRequest

```protobuf
// exa.api_server_pb.RecordCascadeUsageRequest
message RecordCascadeUsageRequest {
  Metadata metadata = 1;
  string trajectory_id = 2;               // Cascade 轨迹 ID
  int32 step_index = 3;                   // 当前步骤索引
  int32 prompt_credits_used = 4;          // 使用的 prompt 信用
  int32 flow_credits_used = 5;             // 使用的 flow 信用
  ConversationalPlannerMode planner_mode = 6;  // 规划模式
}

// RecordCascadeUsageResponse
message RecordCascadeUsageResponse {
  UserStatus user_status = ...;            // 返回更新后的用户状态
}
```

**风控意义：** 每个 Cascade (Agent) 步骤都会上报 `prompt_credits_used` 和 `flow_credits_used`。后端据此追踪配额消耗。

### 3.7 RecordChatRequestRecordRequest

```protobuf
// exa.api_server_pb.RecordChatRequestRecordRequest
message RecordChatRequestRecordRequest {
  Metadata metadata = 1;
  ChatRequest chat_request = 2;            // 聊天请求内容
  bool disable_telemetry = 3;             // 遥测禁用标志
  string deployment = 4;                   // 部署环境
  Timestamp start_time = 5;               // 请求开始时间
  Timestamp end_time = 6;                 // 请求结束时间
  UserStatus user_status = 7;             // 用户状态
  string error = 8;                       // 错误信息
  string request_uid = 9;                 // 请求唯一 ID
}

message BatchRecordChatRequestRecordsRequest {
  repeated RecordChatRequestRecordRequest chat_records = 1;
}
```

**继续收紧这组 batch 录制链：** `RecordChatRequestRecordRequest.Reset` 现在可把 type addr 精确钉到 `0x108ae1e40`，但该 type 当前 **xref = 0**；`BatchRecordChatRequestRecordsRequest.Reset` 对应 `0x10881c220`，其 type xref 也只落在 generated `api_server_pb._ApiServerService_BatchRecordChatRequestRecords_Handler` 的服务端解码 `runtime_newobject(...)`。配套地，`RecordChatRequestRecordRequest.GetChatRequest` / `BatchRecordChatRequestRecordsRequest.GetChatRecords` 目前都只有 descriptor/runtime data ref，而 generated connect wrapper `apiServerServiceClient.BatchRecordChatRequestRecords` (`0x101541b00`) 的当前 xref 也只有函数指针槽 / trampoline / data ref，没有新的业务侧 direct caller。换句话说，这条 `chat_request -> batch record -> send` 链到目前为止依然只停留在 **schema + service-stub** 层，尚未在客户端主路径里静态命中“显式 new `RecordChatRequestRecordRequest` / append `chat_records` / 调 batch sender”的 builder；因此 `RecordChatRequest.chat_request.pinned_context` 也还不能借这条 batch 路径宣称已闭环。

### 3.8 RecordTrajectorySegmentAnalyticsRequest

```protobuf
// exa.api_server_pb.RecordTrajectorySegmentAnalyticsRequest
message RecordTrajectorySegmentAnalyticsRequest {
  Metadata metadata = 1;
  TrajectorySegment trajectory_segment = 2;    // 轨迹段数据
  int32 start_step_index = 3;                  // 起始步骤索引
  int32 start_generator_metadata_index = 4;    // 起始生成器元数据索引
}

// exa.api_server_pb.RecordTrajectorySegmentEventsRequest
message RecordTrajectorySegmentEventsRequest {
  Metadata metadata = 1;
  string trajectory_id = 2;               // 轨迹 ID
  string event_type = 3;                  // 事件类型
  repeated Record records = 4;            // 事件记录列表
  string execution_id = 5;                // 执行 ID（部分消息中为 field 2/4/5）
}
```

### 3.9 RecordProfilingData — 流式性能上报

```protobuf
message RecordProfilingDataRequest {
  oneof chunk {
    RecordProfilingDataHeader header = 1;
    RecordProfilingDataData data = 2;
  }
}

message RecordProfilingDataHeader {
  Metadata metadata = 1;
  string application = 2;
  string resource = 3;
}
```

---

## 4. 系统消息

### 4.1 ExperimentSentryPayload — Sentry 错误上报采样配置

```protobuf
message ExperimentSentryPayload {
  fixed64 sample_rate = 2;                                    // 全局采样率
  map<string, fixed64> procedure_to_sample_rate = 3;          // 按 RPC 方法的采样率
  map<string, fixed64> error_match_to_sample_rate = 5;        // 按错误模式的采样率
  map<string, fixed64> memory_usage_to_sample_rate = 1;      // 按内存用量的采样率
  // update_sample_rate (field 1, oneof) — 动态更新采样率
}
```

**风控意义：** ExperimentSentryPayload 是服务端推送的，意味着服务端可以动态调整特定 RPC 方法或错误模式的采样率来针对性监控。

---

## 5. Prompt Cache Protobuf Schema

从二进制 struct tag 提取的完整 prompt 缓存相关 protobuf 定义：

```protobuf
enum CacheControlType {
  CACHE_CONTROL_TYPE_UNSPECIFIED = 0;
  CACHE_CONTROL_TYPE_EPHEMERAL = 1;
}

message PromptCacheOptions {
  CacheControlType type = 1;  // protobuf:"varint,1,opt,name=type,enum=exa.chat_pb.CacheControlType"
}

message chat_pb.ChatMessagePrompt {
  string message_id = 1;
  codeium_common_pb.ChatMessageSource source = 2;
  string prompt = 3;
  uint32 num_tokens = 4;
  bool safe_for_code_telemetry = 5;
  repeated codeium_common_pb.ChatToolCall tool_calls = 6;
  string tool_call_id = 7;
  PromptCacheOptions prompt_cache_options = 8;
  bool tool_result_is_error = 9;
  repeated codeium_common_pb.ImageData images = 10;
  string thinking = 11;
  string signature = 12;
  bool thinking_redacted = 13;
  repeated codeium_common_pb.PromptAnnotationRange prompt_annotation_ranges = 14;
  string raw_thinking = 17;
  int32 step_idx = 18;
  repeated codeium_common_pb.Media media = 19;
  bytes thinking_signature = 20;
  string provider_assigned_message_id = 21;
}

message CacheBreakpointMetadata {
  uint32 index = 1;                   // 断点索引
  PromptCacheOptions options = 2;     // 缓存选项
  string content_checksum = 3;        // 内容校验和（用于缓存失效判断）
}

message CacheRequestOptions {
  bool enabled = 1;                              // 是否启用缓存
  repeated uint32 cache_breakpoint_indices = 2; // 缓存断点索引列表
}

message ChatStartMetadata {
  uint32 start_step_index = 1;
  int32 checkpoint_index = 2;
  repeated uint32 steps_covered_by_checkpoint = 3;
  google.protobuf.Timestamp created_at = 4;
  int32 latest_stable_message_index = 5;
  repeated CacheBreakpointMetadata cache_breakpoints = 6;
  CacheBreakpointMetadata system_prompt_cache = 7; // 不是 PromptCacheOptions
  google.protobuf.Duration time_since_last_invocation = 8;
  CacheRequestOptions cache_request = 9;
  ContextWindowMetadata context_window_metadata = 10;
}

enum TruncationReason {
  TRUNCATION_REASON_UNSPECIFIED = 0;
  TRUNCATION_REASON_PROMPT_CACHE_TTL_EXPIRED = 1;
  TRUNCATION_REASON_MAX_TOKEN_LIMIT = 2;
}

message ContextWindowMetadata {
  int32 estimated_tokens_used = 1;
  TruncationReason truncation_reason = 2;
}

message ChatModelMetadata {
  int32 last_cache_index = 6;  // 最后缓存位置索引
  ChatStartMetadata chat_start_metadata = 9; // 响应侧缓存元数据容器；strings/struct tag 已直接命中 `bytes,9`，getter 对象槽位在 +0x80
}

message CommandPromptCacheConfig {
  int32 max_tracked_files = 1;     // 最大跟踪文件数
  int32 max_cache_age_seconds = 2; // 缓存最大存活秒数
}

message ApiProviderConfig {
  int32 cache_ttl_minutes = 2;  // 缓存 TTL（分钟）
}

message language_server_pb.GetCompletionsRequest {
  bool disable_cache = 8;  // 禁用缓存开关
}

message api_server_pb.GetChatMessageRequest {
  codeium_common_pb.Metadata metadata = 1;
  string prompt = 2;
  repeated chat_pb.ChatMessagePrompt chat_message_prompts = 3;
  bool use_internal_chat_model = 5;
  codeium_common_pb.Model internal_chat_model = 6;
  api_server_pb.ChatMessageRequestType request_type = 7;
  codeium_common_pb.CompletionConfiguration configuration = 8;
  codeium_common_pb.ExperimentConfig experiment_config = 9;
  repeated chat_pb.ChatToolDefinition tools = 10;
  chat_pb.ChatToolChoice tool_choice = 12;
  chat_pb.PromptCacheOptions system_prompt_cache_options = 13;
  string chat_model_name = 14;
  cortex_pb.CortexTrajectoryReference trajectory_reference = 15;
  string prompt_id = 17;
  codeium_common_pb.ProviderSource provider_source = 18;

**`CortexTrajectoryReference` 布局：** 这颗 request/chat 侧已经出现过的引用对象，getter 现在可直接落成：`trajectory_id(+0x08..+0x10)`、`trajectory_type(+0x18)`、`step_index(+0x1c)`、`step_type(+0x20)`、`reference_type(+0x24)`。这条信息同时纠正了 branch 链上一处旧误判：`BranchFromTrajectoryAtIndex` 里参与筛选的 `+0x24 == 1`，当前不是 source trajectory step 本体字段，而是**伴随的 `CortexTrajectoryReference.reference_type`**。配套 raw enum strings 也已收成：**`UNSPECIFIED(0) / PRUNE(1) / FORK(2)`**。
**request-id 级对位：** 标准 chat path `GetChatMessage.func3` 会把 `GetChatMessageRequest.trajectoryReference(+0x98)` 原样透传给 `StreamGenerateContent(x4)`；而 `StreamGenerateContent` 的四段分支直接读取这颗 `x4` 的 `+0x08/+0x10` 与 `+0x1c`。因此这条 getter 也直接解释了 chat 请求侧四段 `request_id` 的后两段：**`trajectory_id` 与 `step_index`。**
**`gemini_coder.Step` 近端布局：** 与上面的 trajectory/reference 链配套，`gemini_coder.Step` 当前 getter 也已直接落成：`type(+0x08)`、`status(+0x0c)`、`metadata(+0x10)`、`error(+0x18)`、`permissions(+0x20)`、`task_details(+0x28)`、`step oneof pair(+0x30/+0x38)`。配套 oneof getter 当前至少可直接对齐出 `GetCheckpoint()` 命中 tag `&PTR_DAT_107964260`、`GetEphemeralMessage()` 命中 tag `&PTR_DAT_1079642a0`。结合 raw enum strings，这条链里还可以继续实名两颗 magic number：**`StepType.0x17 = CORTEX_STEP_TYPE_VIEW_FILE_OUTLINE`**、**`StepStatus.3 = CORTEX_STEP_STATUS_PENDING`**。这说明 chat/prompt converter 链里围绕 `step.type/status/oneof payload` 的过滤逻辑，当前已经能落到真实字段，而不再只是“某个 step 头部偏移”的猜测。
**`Step.WhichStep()` 的几个关键值：** 结合 `GetCheckpoint()` / `GetEphemeralMessage()` / `GetConversationHistory()` / `GetKnowledgeArtifacts()` / `GetSystemMessage()` 的 oneof tag 对齐，当前已可直接把 5 个 `WhichStep()` 返回值实名为：`0x1e = checkpoint`、`0x67 = ephemeral_message`、`0x6f = conversation_history`、`0x70 = knowledge_artifacts`、`0x72 = system_message`。这正好对应上面两张 chatconverter kind-map 当前可见的全部条目。但新的 `TrajectoryChatJudgeConverter.StepToJudgeString` 定点 decompile 也说明：运行时并**不**直接查 `DAT_108eb4f60 / DAT_108eb4f68` 这两张全局 kind-map，而是对 converter 自身持有的 map 做 `runtime_mapaccess2_fast32(&DAT_108227ee0, self+0x08, step.type(+0x08))`。因此这两张 kind-map 当前更稳地应看成 **init 期分类/注册资产**，不是运行时唯一 dispatch 点。
**prompt 侧 step-type allow-list：** `prompt_prompt_map_init_0()`（`0x1013eae50`）当前已可直接看到对 `DAT_108237660` 连续写入 9 个 step-type 字符串键，具体为：`CORTEX_STEP_TYPE_CODE_ACTION`、`CORTEX_STEP_TYPE_GIT_COMMIT`、`CORTEX_STEP_TYPE_GREP_SEARCH`、`CORTEX_STEP_TYPE_VIEW_FILE`、`CORTEX_STEP_TYPE_RUN_COMMAND`、`CORTEX_STEP_TYPE_FIND`、`CORTEX_STEP_TYPE_COMMAND_STATUS`、`CORTEX_STEP_TYPE_CLIPBOARD`、`CORTEX_STEP_TYPE_VIEW_FILE_OUTLINE`。因此 `shouldFilterTrajectoryStep(...)` 的非特殊分支，当前可直接视为对这 9 类 step-type 的字符串 allow-list 检查。
**no-op converter 对应的 `WhichStep()` 值：** 与上面的两张 kind-map 相邻，`chatconverters.init` 还会安装 10 个 `NewNoOpStringConverterFn`。这些常量值当前已能通过 `Step.Get*` getter 批量映射直接落成：`0x0c = finish`、`0x14 = planner_response`、`0x24 = suggested_responses`、`0x31 = tool_call_proposal`、`0x32 = tool_call_choice`、`0x34 = trajectory_choice`、`0x5d = task_boundary`、`0x5e = notify_user`、`0x66 = knowledge_generation`、`0x74 = agency_tool_call`。这说明 prompt/chat converter 初始化期除了建过滤表，还会给一组特定 step-kind 预装**空字符串 converter**。同时，`ephemeral_message / system_message / conversation_history / knowledge_artifacts` 这 4 类 step 现在也已看到独立 converter 家族与 `ToOutputString` 实装：`system_message` 会把消息正文包进 XML tag，`conversation_history` 与 `knowledge_artifacts` 直接回传 payload string，而 `ephemeral_message` 则在 inline content 之外，还会对一颗 path-like 字段尝试 `os.ReadFile(...)` 并拼接文件内容。
**`CortexStepMetadata` 后段布局：** 这颗 step 头部 metadata 当前也已直接落成后半段字段：`cortex_request_source(+0xf8)`、`tool_call_output_tokens(+0xfc)`、`source_trajectory_step_info(+0x100)`、`snapshot_metadata(+0x108)`、`internal_metadata(+0x110)`、`wait_for_previous_tools(+0x118)`。而 `CortexRequestSource` 的 descriptor hex 也已经把当前可见值顺序钉实为 **`UNSPECIFIED=0`、`CASCADE=1`、`USER_IMPLICIT=2`**。这直接纠正了前面对 `shouldFilterTrajectoryStep(...)` 的宽猜：其中那颗 `metadata(+0xf8) == 1`，当前应直接读成 **`cortex_request_source == CORTEX_REQUEST_SOURCE_CASCADE(1)`**。
**`CortexStepMetadata.source` 边界与精确枚举：** 与上面的 `cortex_request_source(+0xf8)` 分开，`CortexStepMetadata.GetSource` 当前直接读 `+0x38`。现有多条构造链已能稳定写到这颗位：`createErrorStepMetadata -> 5`，`documentToStep / userInputStepFromRequest / codeActionIntentToStep -> 4`，`injectUserMessageStep / injectToolCallStep -> 6`。同时还补了两条 `SYSTEM(5)` 的正向写点：`mixins.GetConversationalHooks.NewMessageDeliveryHook.func3` 与 `language_server.(*Server).CopyTrajectory` 也都可直接看到 `runtime_newobject(&DAT_108c26aa0)` 后执行 **`*(metadata + 0x38) = 5`**。而 `CortexStepSource` 的 descriptor hex 也已把当前可见值顺序钉实为 **`UNSPECIFIED=0`、`MODEL=2`、`USER_IMPLICIT=3`、`USER_EXPLICIT=4`、`SYSTEM=5`、`SYSTEM_SDK=6`**。因此 schema 侧现在可以把这两颗“source”明确拆成：**`source(+0x38)` = step-level source / CortexStepSource，`cortex_request_source(+0xf8)` = request-level source / CortexRequestSource**；并把现有构造点直接实名为 `createErrorStepMetadata -> SYSTEM(5)`、`documentToStep / userInputStepFromRequest / codeActionIntentToStep -> USER_EXPLICIT(4)`、`injectUserMessageStep / injectToolCallStep -> SYSTEM_SDK(6)`。
**`StepToJudgeString` source 黑名单：** `PTR_DAT_108e22bf0 / DAT_108e22bf8` 当前已可直接读成一颗长度为 `1` 的 int32 数组，内容是 **`[5]`**。结合上面的 `CortexStepSource` 数值表，这说明 `TrajectoryChatJudgeConverter.StepToJudgeString` 开头那条 source 黑名单当前只屏蔽 **`CORTEX_STEP_SOURCE_SYSTEM(5)`**，不是一组未命名 source 值。
**`cortex_request_source` 的正向写点：** `cortex_implicit.(*UserImplicitTrajectoryWrapper).AddOrUpdateCascadeStep` 当前可直接看到：先取 `step.metadata = *(step + 0x10)`，读 `step.metadata.source(+0x38)` 做前置分支；若命中 `USER_EXPLICIT(4)` 且 `step.type != 0xe` 则提前返回，否则执行 **`*(step.metadata + 0xf8) = 1`**。结合上面的 `CortexRequestSource` 数值表，这里就是把 **`CortexStepMetadata.cortex_request_source` 后置补写成 `CORTEX_REQUEST_SOURCE_CASCADE(1)`**。这也把前面“`+0xf8` 更像 patch-up/merge 结果”的判断推进成了函数级闭环：它至少在这条 implicit/cascade trajectory 更新链上有了明确写点。
**`MODEL(2)` 的正向写点与 `0xe` 边界：** `gemini_coder_framework_generator.(*InjectedPlannerGenerator).Generate` 当前也已可直接看到 `runtime_newobject(&DAT_108c26aa0)` 后执行 **`*(metadata + 0x38) = 2`**，因此 `CortexStepMetadata.source = CORTEX_STEP_SOURCE_MODEL(2)` 现在也有了明确业务写点。与此同时，重新对 `CortexStepType` descriptor hex 定点后，当前可见公开枚举值从 `VIEW_CODE_ITEM(0xd)` 直接跳到 `ERROR_MESSAGE(0x11)`，并没有露出 `0xe` 对应的名字。因此 `AddOrUpdateCascadeStep` 里的 `step.type != 0xe` 当前应继续保守写成：**一颗未在当前公开 `CortexStepType` descriptor 中露名的内部/遗留 type 值**。
**`USER_IMPLICIT(3)` 的负证据边界：** 继续按汇编窗口重扫所有引用 `DAT_108c26aa0 = CortexStepMetadata` 的函数后，当前已能明确落常量的 `source(+0x38)` 只有 `2/4/5/6`，也就是 `MODEL / USER_EXPLICIT / SYSTEM / SYSTEM_SDK`；**没有**看到把 `3 = CORTEX_STEP_SOURCE_USER_IMPLICIT` 直接写进 `source(+0x38)` 的同级别窗口。因此 schema 侧当前应明确保留这个缺口：`USER_IMPLICIT(3)` 已知存在于枚举表里，但**尚未**拿到与 `MODEL(2)` / `USER_EXPLICIT(4)` / `SYSTEM(5)` / `SYSTEM_SDK(6)` 同等级别的直写函数闭环。
**`BrowserSubagent` 排除证据：** `Step.GetBrowserSubagent()` 的 oneof tag 现在已可直接对齐到 `&PTR_DAT_1079578a0`；对应 `CortexStepBrowserSubagent` getter 也已补齐为 `task(+0x08..+0x10)`、`reused_subagent_id(+0x18..+0x20)`、`recording_name(+0x28..+0x30)`、`media(+0x38..+0x48)`、`result(+0x50..+0x58)`、`task_name(+0x60..+0x68)`、`task_summary(+0x70..+0x78)`、`recording_path(+0x80..+0x88)`、`recording_generation_status(+0x90)`、`subagent_id(+0x98..+0xa0)`、`skipped(+0xa8)`、`scratchpad_path(+0xb0..+0xb8)`。这直接解释了 `createUserResponseStep` 里那段看似“复制 `+0x38/+0x40/+0x48`”的窗口：它当前更稳地是在复制 **`BrowserSubagent.media` 三元组**，不是在透传 `CortexStepMetadata.source(+0x38)`。因此 `createUserResponseStep` 当前也应从 `USER_IMPLICIT(3)` 的优先候选写点里排除。
**`USER_IMPLICIT(3)` 的一个反例边界：** 在 `documentToStep`、`cciToStep`、`codeActionIntentToStep`、`userInputStepFromRequest` 等典型窗口里，`source(+0x38)=4` 周围经常会紧邻 `#3` 常量；但从 `gemini_coder.Step` 已知布局看，这颗相邻的 `3` 对应的是外层 **`Step.status(+0x0c) = CORTEX_STEP_STATUS_PENDING(3)`**，不是 `CortexStepMetadata.source = USER_IMPLICIT(3)`。因此 schema 侧当前也要明确这一点：**“窗口里出现 3” 不等于 “source=USER_IMPLICIT(3)”**。
**`PreToolHookConverter` 的 typed-merge 边界：** `sdk.(*PreToolHookConverter).ToolCallToCortexStep` 里那次 `config.MergeConfigs(..., metadata)` 当前可通过类型参数链直接对齐到 `CortexStepMetadata`：`PTR_DAT_1079493b0 -> 107f1ba20`，其中 `qword[6] = DAT_108c26aa0 = CortexStepMetadata`，而配对表 `107962600` 又直接挂着 `_ptr_CortexStepMetadata_.ProtoReflect`。因此 schema 侧现在可以明确写成：这条链做的是**typed `CortexStepMetadata` merge**，而不是泛泛的匿名 config merge。它目前仍未闭环到 `source = USER_IMPLICIT(3)`，但在所有“间接赋值”候选里，这条链的优先级已经明显上升。
**`MergeConfigs` 本体语义：** `cortex_config.MergeConfigs_go.shape.ptr_uint8_` 当前本体可直接落成：若 base 为空，则 `proto.Clone(override)`；否则先 `proto.Clone(base)`，再对 clone 执行 `proto.Merge(clone, override)`。因此在上面的 `PreToolHookConverter.ToolCallToCortexStep` 语境里，`CortexStepMetadata.source` 这类字段当前更像**可能被上游 override metadata 继承**，而不是由 `ToolCallToCortexStep` 在本地逐字段常量写出。这个结论仍未把 `USER_IMPLICIT(3)` 彻底闭环，但已经把“间接来源”的具体机制收紧到了 `proto.Merge`。
**`PreToolHookConverter` 的控制流边界：** 现有反编译窗口还显示，`ToolCallToCortexStep` 不是无条件走这次 typed `CortexStepMetadata` merge；只有在 `applyPreToolHooks()` 返回后的 **hook-result flag byte (`+0x5f`) 为真** 时，函数才会 new 一颗 `CortexStepMetadata` override，并调用 `MergeConfigs(CortexStepMetadata, base, override)`。因此 schema 侧当前更稳的说法应是：这条链描述的是**pre-tool hook 命中后的条件性 metadata 继承机制**，不是所有 tool-call step 的默认 metadata 写入路径。
**pre-hook MCP 返回形状的边界：** `CustomizationMixinWrapper.PreInvocationHooks.NewCustomPreHooksMcpHook.func1` 当前明确调用的是 **`callMCPTool<InjectSteps []injectedStep>`**，命中后主路径继续走 `injectSteps(...)`；在当前窗口里并没有直接调用 `callMCPTool<AllowTool,DenyReason,Overwrite>`。因此 schema 侧现在更稳地应把这条 pre-hook 路径理解成：**以注入步骤为主的 hook 机制，可在命中后间接触发 typed `CortexStepMetadata` merge**；而不是一颗已经静态暴露为 `allow_tool.overwrite.source` 的简单 overwrite 决策结构。
**`injectSteps` 的 JSON 形状边界：** `injectSteps(...)` 当前只识别 injected-step kind **`"tool_call"`** 与 **`"user_message"`**。前者要求元素 `slot[2]` 非空并继续走 `injectToolCallStep(...)`，后者要求 `slot[3]` 非空并继续走 `injectUserMessageStep(...)`；若 kind 不匹配则直接报 “unrecognized command”。当前这个 injected-step 路径里并**没有**看到显式的 metadata/source 覆写字段。因此 schema 侧更稳的说法应是：pre-hook MCP 当前公开暴露出来的是**步骤注入协议**，而不是一套显式可控的 `metadata.source` overwrite 协议。
**injected-step 与 source 的组合结论：** 现有静态证据已经能把两类 injected-step 的落地点和 source 一起钉住：`injectToolCallStep -> CORTEX_STEP_SOURCE_SYSTEM_SDK(6)`，`injectUserMessageStep -> CORTEX_STEP_SOURCE_SYSTEM_SDK(6)`。因此把它们和上面的 injected-step kind 分发规则合起来看，当前更稳的 schema 结论是：**pre-hook MCP 暴露出来的 injected-step 协议本身，只能稳定生成 `SYSTEM_SDK(6)` 的 step**；它不能直接解释 `USER_IMPLICIT(3)`，后者若还要沿 pre-hook 线闭环，只能继续去看 typed `CortexStepMetadata` merge 的间接继承。
**`applyPreToolHooks()` 返回对象的 schema 侧边界：** 尾段当前会 `proto.Clone(&PTR_DAT_10795d700, ...)`，而 `PTR_DAT_10795d700` 已可通过 `_ptr_ChatToolCall_.ProtoReflect` 对齐到 `codeium_common_pb.ChatToolCall`。clone 完成后，代码只稳定改写 `+0x28/+0x30`，也就是 `ChatToolCall.arguments_json`。因此 schema 侧当前可以明确写成：这条 allow-tool/pre-hook 路径当前最直接产出的是**覆写后的 `ChatToolCall.arguments_json` JSON 字符串**；它并未在当前窗口里直接暴露 `metadata.source` 的 schema 字段。
**`applyPreToolHooks()` 返回形态：** 结合 `ToolCallToCortexStep` 的 callsite，当前已经可以把它继续收紧为一组 **`(modified_tool_call *ChatToolCall, changed bool, err error)`**：只有在 overwrite map 累积后的 JSON 与原 `ChatToolCall.arguments_json` 发生差异时，callee 才 clone 一份 `ChatToolCall` 作为 `modified_tool_call` 返回并置 `changed=1`；否则走“无变化”返回。于是 schema 侧现在也可以更明确地写成：pre-hook allow-tool 路径当前对后续 step metadata 的直接贡献，是**可选的 `modified_tool_call`**，而不是一颗单独的 metadata/source patch message。
**`CortexStepMetadata` 的 tool-call 相关 getter：** 当前已可直接确认 `GetToolCall = +0x40`、`GetModifiedToolCall = +0x48`、`GetArgumentsOrder = +0x50..+0x68`。把这一点代回 `PreToolHookConverter.ToolCallToCortexStep` 的 typed merge 窗口后，可以进一步收紧为：该链当前只稳定对 override metadata 写 **`modified_tool_call(+0x48)`**，而这个值又来自上面已钉实的、经 `applyPreToolHooks()` 改写过 `arguments_json` 的 `ChatToolCall` clone。因此 schema 侧当前更稳的结论应是：**pre-hook 线主要在覆写 `metadata.modified_tool_call`，不是在直接覆写 `metadata.source`**。
**`CortexStepSource` 的消费侧边界：** 继续按相关包做更宽的 source 消费扫描后，当前除了已经钉住的 `AddOrUpdateCascadeStep`（前置判断 `USER_EXPLICIT(4)`）与 `TrajectoryChatJudgeConverter.StepToJudgeString`（黑名单 `SYSTEM(5)`）之外，**没有**再看到新的业务级 `source(+0x38)` 比较点。因此 schema 侧当前更稳地应把 `CortexStepSource` 看成一类**以 provenance/记录为主的标签枚举**；`USER_IMPLICIT(3)` 也因此继续保持为“枚举已知、活跃写点未见”的保守缺口。
  codeium_common_pb.Language language = 19;
  codeium_common_pb.ModelInfo custom_model_info_override = 20;
  bool enable_ai_credits = 21;
}

message api_server_pb.GetStreamingModelAPITextCompletionRequest {
  codeium_common_pb.Metadata metadata = 1;
  codeium_common_pb.Model model = 2;
  string system_prompt = 3;
  repeated chat_pb.ChatMessagePrompt chat_message_prompts = 4;
  codeium_common_pb.CompletionConfiguration completion_configuration = 5;
  api_server_pb.ChatMessageRequestType request_type = 6;
  chat_pb.PromptCacheOptions system_prompt_cache_options = 7;
  codeium_common_pb.ModelInfo override_model_info = 8;
}

message v1internal.TabChatRequest {
  string project = 1;
  api_server_pb.GetChatMessageRequest request = 2;
}

message v1internal.TabChatResponse {
  api_server_pb.GetChatMessageResponse response = 1;
}

message api_server_pb.GetChatMessageResponse {
  string message_id = 1;
  string delta_text = 3;
  uint32 delta_tokens = 4;
  codeium_common_pb.StopReason stop_reason = 5;
  repeated codeium_common_pb.ChatToolCall delta_tool_calls = 6;
  codeium_common_pb.ModelUsageStats usage = 7;
  string delta_thinking = 9;
  bytes delta_signature = 10;
  bool thinking_redacted = 11;
  double latency = 12;
  codeium_common_pb.CitationMetadata citation_metadata = 17;
  string delta_raw_generation = 18;
  string sherlog_link = 19;
  string trace_id = 20;
  string stop_message = 21;
  repeated google.internal.cloud.code.v1internal.Credits consumed_credits = 22;
  string response_model = 23;
  string provider_assigned_message_id = 24;
}

message api_server_pb.GetStreamingModelAPITextCompletionResponse {
  codeium_common_pb.CompletionDeltaMap delta_map = 1;
}

message cortex_pb.CortexStepGeneratorMetadata {
  ChatModelMetadata chat_model = 1;
  repeated uint32 step_indices = 2;
  CascadePlannerConfig planner_config = 3;
  string execution_id = 4;
  string error = 5;
  InjectedResponseMetadata injected = 7;
}

message ModelUsageStats {
  int64 cache_write_tokens = 4;  // 缓存写入 token 数
  int64 cache_read_tokens = 5;   // 缓存读取 token 数
}

message RecordReadUrlContentRequest {
  bool is_cached = 5;  // 内容是否来自缓存
}

message UserSettings {
  repeated ModelConfig cached_cascade_model_configs = 52;
  repeated ModelSort cached_cascade_model_sorts = 53;
}
```

**2API 关键：** Prompt Cache 相关字段**不在** `v1internal.GenerateContentRequest`。当前静态更支持把它们分成两层看：**request 侧**是 `chat_pb.ChatMessagePrompt.prompt_cache_options`、`api_server_pb.GetChatMessageRequest.system_prompt_cache_options`、`api_server_pb.GetStreamingModelAPITextCompletionRequest.system_prompt_cache_options`、`language_server_pb.GetCompletionsRequest.disable_cache`；**response 侧**是 `ChatModelMetadata.chat_start_metadata` 里的 `cache_breakpoints` / `system_prompt_cache` / `cache_request`，其中 `content_checksum` 属于 `CacheBreakpointMetadata`。

**补充：** request 侧 per-prompt 这条链现在也已是 descriptor 级真值：`PromptCacheOptions.type = 1`、`CacheControlType = {0=UNSPECIFIED, 1=EPHEMERAL}`、`ChatMessagePrompt.prompt_cache_options = 8`。这和反编译里 `generator.setCacheBreakpoint -> PromptCacheOptions.type=1 -> ChatMessagePrompt(+0x60)` 是相互印证的。另一个容易混淆的点是：`chat_pb.GetChatMessageRequest` 也是独立 message，但它当前 descriptor 只见 `metadata/chat_messages/active_document/context_inclusion_type/chat_model/system_prompt_override/...`，**未见** `system_prompt_cache_options`；真正带请求级 `system_prompt_cache_options` 的是 `api_server_pb.GetChatMessageRequest` 与 `api_server_pb.GetStreamingModelAPITextCompletionRequest`。

**补充：** 聊天包装层与流式响应本体也已能 descriptor 级落地：`TabChatRequest = { project=1, request=2(api_server_pb.GetChatMessageRequest) }`，`TabChatResponse = { response=1(api_server_pb.GetChatMessageResponse) }`。而 `GetChatMessageResponse` 本身是 `delta_text/delta_tokens/delta_tool_calls/usage/delta_thinking/latency/sherlog_link/trace_id/...` 这一层，**没有直接出现** `ChatModelMetadata` / `ChatStartMetadata`；当前 descriptor 更支持把这组缓存元数据挂在 `cortex_pb.CortexStepGeneratorMetadata.chat_model = 1 -> ChatModelMetadata.chat_start_metadata = 9` 这条链上。配套 transport 事实也已闭环：`getChatMessageTabModel.func1` 成功支路直接做 `protojson.Unmarshal(v1internal.TabChatResponse)`，随后把 `TabChatResponse.response` 原样送入输出 channel；因此 `provider_assigned_message_id` 若出现在 tab-model JSON 的 `response` 里，当前可以经这条 `response=1(*api_server_pb.GetChatMessageResponse)` 的嵌套关系被隐式带入。

**再补最后一跳：** `ChatStartMetadata` 当前已不止停在 `CortexStepGeneratorMetadata` 本体。`trajectory.proto` 直接确认 `gemini_coder.Trajectory.generator_metadata = 3`（repeated `CortexStepGeneratorMetadata`）；`jetski_cortex.proto` 进一步确认 `StreamAgentStateUpdatesRequest = { conversation_id=1, subscriber_id=2 }`、`GeneratorMetadatasUpdate.generator_metadatas = 2`、`TrajectoryUpdate.generator_metadatas_update = 2`、`AgentStateUpdate.main_trajectory_update = 7`、`StreamAgentStateUpdatesResponse.update = 1`。因此静态 transport 链现在可写成：`StreamAgentStateUpdatesResponse.update -> AgentStateUpdate.main_trajectory_update -> TrajectoryUpdate.generator_metadatas_update -> GeneratorMetadatasUpdate.generator_metadatas[] -> CortexStepGeneratorMetadata.chat_model -> ChatModelMetadata.chat_start_metadata`；也就是说，这组缓存元数据更像 trajectory / agent-state 更新流的一部分，而不是 `TabChatResponse.response` 的普通 delta 帧字段。

**再补 service/前端出口：** 当前对外暴露给 extension.js 的实时 trajectory 流，descriptor 更支持走 `language_server_pb.LanguageServerService.StreamUserTrajectoryReactiveUpdates`，其签名是 `reactive_component_pb.StreamReactiveUpdatesRequest -> StreamReactiveUpdatesResponse`，而不是直接把 `jetski_cortex_pb.StreamAgentStateUpdatesResponse` 暴露给前端。已确认 `StreamReactiveUpdatesRequest = { protocol_version=1, id=2, subscriber_id=3 }`，`StreamReactiveUpdatesResponse = { version=1, diff=2 }`；其中 `diff` 是通用 patch 容器 `MessageDiff -> FieldDiff -> SingularValue/RepeatedDiff/MapDiff`。因此更稳的静态结论是：`StreamAgentStateUpdatesResponse` 更像内部 typed trajectory update，而前端看到的实时更新出口是 reactive diff 流。

**继续收紧：** 反汇编已把这条 generic diff 流进一步收紧到 `jetski_cortex_pb.ImplicitTrajectory`。`language_server.(*Server).StreamUserTrajectoryReactiveUpdates` (`0x101989310`) 的核心路径在加载 `Server+0xe0` 后，与 `implicit.(*UserImplicitTrajectoryManager).StreamReactiveUpdates` (`0x101506500`) 呈现同一条调用骨架；后者再直接走 `ReactiveComponentServer[*jetski_cortex_pb.ImplicitTrajectory].StreamReactiveUpdates` / `streamReactiveUpdatesImpl`。与此同时，二进制里虽然也编进了 `ReactiveComponentServer[*CascadeTrajectorySummaries]` 与 `[*CascadeState]` 两套 reactive state，但当前**用户轨迹实时流**的最强静态证据更支持它挂在 `UserImplicitTrajectoryManager` 下面，因此这条流不要再宽泛写成“任意 trajectory update 总线”。

**补充：** trajectory 摘要链也已 descriptor 级落地：`language_server_pb.GetAllCascadeTrajectoriesResponse.trajectory_summaries = 1`，其 map value 是 `jetski_cortex_pb.CascadeTrajectorySummary`；`extension_server_pb.UpdateCascadeTrajectorySummariesRequest.summaries = 1`，`ConversationPickerRequest = { summaries=1, current_cascade_id=2, current_workspace_normalized_path=3, current_workspace_uri=4 }`，`ConversationPickerResponse = { chat_message=1, selected_cascade_id=2, deleted_cascade_ids=3 }`。`CascadeTrajectorySummary` 当前已见 `summary/step_count/last_modified_time/trajectory_id/status/created_time/waiting_steps/workspaces/last_user_input_time/latest_notify_user_step/latest_task_boundary_step/annotations/last_user_input_step_index`，其中 `annotations` 进一步是 `title/tags/archived/archival_status_timestamp/starred/last_user_view_time`。这说明前端 conversation picker / trajectory list 看的主要是摘要 map，而不是整条 `Trajectory` 或 `ChatStartMetadata` 直出。

**补充：** 与之并列的 user trajectory 拉取/调试接口也已 descriptor 级落地：`GetUserTrajectoryDebugRequest = { include_all_trajectories=1 }`，`GetUserTrajectoryDebugResponse = { mainline=1(*jetski_cortex_pb.ImplicitTrajectory), granular=2(*gemini_coder.Trajectory), supercomplete=3(*language_server_pb.SupercompletePromptTrajectory) }`；`GetUserTrajectoryDescriptionsResponse.trajectories = 1 (*cortex_pb.ImplicitTrajectoryDescription)`；`GetUserTrajectoryRequest = { trajectory_id=1 }`，`GetUserTrajectoryResponse = { trajectory=1(*gemini_coder.Trajectory) }`。其中 `SupercompletePromptTrajectory = { trajectory=1, included_steps=2 }`，`ImplicitTrajectoryDescription = { trajectory_id=1, trajectory_scope=2, current=3 }`。这说明“user trajectory”并不是单一消息：实时流偏 `ImplicitTrajectory`，全量拉取偏 `Trajectory`，调试视图则拆成 `mainline/granular/supercomplete` 三路。

**再收一层：** `UserImplicitTrajectoryManager` 当前还存在一条独立的 `trajectoryKey -> persistedId` 管理链。`asyncLoadTrajectoryKeyToIdMapFromDisk.func1` (`0x101507730`) 会枚举 saver 的 `ListIDs`，逐条 `Load` 后过滤 `getTrajectoryType()==1`，再用 `implicit.createTrajectoryKeyFromScope` (`0x10150e080`) 生成 scope key 并写回 `manager+0x78` 这张 map；`GetUserTrajectoryKeyToIdMap` (`0x101506330`) 则只是把这张 map 拷贝出来。与此同时，`GetTrajectoryById` (`0x101507990`) 直接经 saver `Load(id)` 拉取单条轨迹，`saveTrajectory` (`0x101507520`) 在同一分支上又把 `UserImplicitTrajectoryWrapper.CascadeID()` 作为 saver key 传给保存链。更稳的静态结论因此是：这里对外暴露的 `trajectory_id` 更像**持久化 load/save id**，而不是 workspace/path 派生的 scope key。

**纠正一个过宽表述：** `GetUserTrajectoryDescriptions` 虽然确实先取 `trajectoryKey -> persistedId` map，再按 workspace 过滤 active trajectories，但 response 里的 `ImplicitTrajectoryDescription.trajectory_id` **不是**直接塞 map value。`language_server.(*Server).GetUserTrajectoryDescriptions` (`0x101988ec0`) 在 `mapaccess2_faststr` 命中 active wrapper 后，会调用 `UserImplicitTrajectoryWrapper.TrajectoryID()` (`0x10150c030`) 写入 `trajectory_id`；而 `current` 位则是把 `UserImplicitTrajectoryWrapper.CascadeID()` (`0x10150c1a0`) 与那张 key->id map 的 value 做比较得到。更稳的静态解释因此是：`description.trajectory_id = 内部 trajectory_id`，`description.current = (active wrapper 的 cascade_id 是否等于 persistedId map value)`。

**继续收口：** `StreamReactiveUpdatesRequest.id` 也终于不再只是“另一段未知字符串”。`traj.(*Trajectory).ToProto` (`0x101504040`) 会把 `[traj+0x20]` 作为 `pprof.Labels("trajectory_id", value)` 的 value，其中 key 对应的 rodata 地址 `0x10200d7c8` 直接可见字面量 `trajectory_id`；而 `UserImplicitTrajectoryWrapper.initReactiveState` (`0x101509870`) 创建 `ReactiveComponentServer[*ImplicitTrajectory].NewReactiveState` 时，喂给 reactive state 的正是同一段 `[traj+0x20]`。因此当前最强静态解释已可收紧为：`StreamReactiveUpdatesRequest.id` 更像**wrapped `traj.Trajectory` 的内部 `trajectory_id`**，而不是 `trajectoryKey`。但它与上面 saver `Load(id)` / `CascadeID()` 那条“对外 `trajectory_id`”是否运行时恒等，当前仍未最终闭环，文档里仍不要写死成同一个值。

**再向前补生成点：** `traj.NewTrajectory` (`0x101503990`) 现在也能看清是**连续两次** `googleuuid/uuid.NewRandom`，随后各自 `encodeHex -> slicebytetostring`。其后续字段搬运显示：第一段 UUID 被放到后续 `traj.(*Trajectory).ToProto` 标成 `trajectory_id` 的那组字段；第二段 UUID 则可经 `UserImplicitTrajectoryWrapper.CascadeID()` (`0x10150c1a0`) 落到 `saveTrajectory` 使用的 saver key。也就是说，这里不是“一个 ID 多处复用”，而是从构造阶段就分成了两条：**reactive state / 内部 trajectory_id** 与 **persisted saver key / cascade_id**。

**把 `GetUserTrajectory` 返回链也补齐：** `saveTrajectory` (`0x101507520`) 在 `getTrajectoryType()==1` 分支里会先取 `UserImplicitTrajectoryWrapper.CascadeID()` 作为 saver key，再取 `UserImplicitTrajectoryWrapper.GetTrajectory()`，并把 `GetTrajectory()` 的返回值写进持久化 payload 的 `+0x08` 字段；`language_server.(*Server).GetUserTrajectory` (`0x101988b40`) 后续经 `GetTrajectoryById -> saver.Load(id)` 取回同类 payload，再把 loaded payload 的 `+0x08` 直接拷到 `GetUserTrajectoryResponse.trajectory`。因此当前最强静态解释已经可以收紧为：`GetUserTrajectoryRequest.trajectory_id` 更像 persisted saver id（≈ `cascade_id`），而 `GetUserTrajectoryResponse.trajectory` 则是该 persisted entry 中保存的 `*gemini_coder.Trajectory`；其内部 `trajectory_id` 更接近 `traj.(*Trajectory).ToProto` 产物里的内部 trajectory id，而不是 request id 本身。

**再补一条 direct typed 拉取链：** `language_server_pb.GetCascadeTrajectoryGeneratorMetadataRequest = { cascade_id=1, generator_metadata_offset=2, include_messages=3 }`，response 则是 `GetCascadeTrajectoryGeneratorMetadataResponse.generator_metadata = 1 (*cortex_pb.CortexStepGeneratorMetadata)`。因此除了 reactive diff 流和 summaries map 外，前端/IDE 侧还存在一条**显式按 offset 拉取 generator metadata** 的 typed 接口；结合前面已确认的 `CortexStepGeneratorMetadata.chat_model -> ChatModelMetadata.chat_start_metadata`，这也是 `ChatStartMetadata` 能被前端链路按需拿到的直接入口之一。

**补充：** 直接对现装 `language_server_macos_arm` 做 raw bytes 前缀 descriptor 解析后，`ChatStartMetadata` / `CacheBreakpointMetadata` / `CacheRequestOptions` / `ContextWindowMetadata` 已能落到字段级真值：`ChatStartMetadata.start_step_index = 1`、`checkpoint_index = 2`、`steps_covered_by_checkpoint = 3`、`created_at = 4`、`latest_stable_message_index = 5`、`cache_breakpoints = 6`、`system_prompt_cache = 7`、`time_since_last_invocation = 8`、`cache_request = 9`、`context_window_metadata = 10`；`CacheRequestOptions.enabled = 1`、`cache_breakpoint_indices = 2`；`CacheBreakpointMetadata.index = 1` 且类型是 `uint32`。`TruncationReason` 也已从同一路径落到精确 number：`UNSPECIFIED = 0`、`PROMPT_CACHE_TTL_EXPIRED = 1`、`MAX_TOKEN_LIMIT = 2`。同时，request 级字段号的旧文档要纠正：`GetChatMessageRequest.system_prompt_cache_options = 13`，`GetStreamingModelAPITextCompletionRequest.system_prompt_cache_options = 7`。

**补充：** `ChatStartMetadata.system_prompt_cache` 当前 strings 更支持它的类型是 `CacheBreakpointMetadata`，不是 `PromptCacheOptions`；此前把 `content_checksum` 当作请求必填也是过度推断，当前更像响应回传的缓存命中/断点元数据。仓内若仍存在外层 `cacheRequestOptions.enabled/cacheBreakpointIndices` 注入，只能视为**旧兼容实现**，不代表当前官方 live 行为。当前已抽出的 `GetChatMessage` 主函数块里，也**未见稳定的 request 对象 `+0x80` 直接写入**；可见的 `+0x80` 写入更像局部 slice/临时结构，离 `GetChatMessageRequest.system_prompt_cache_options` 的 getter 还差一步。进一步定点到 `api_server_client` 后，`ApiServerClientV2.GetChatMessage (0x101842300)` 也已确认只是路由：`shouldUseChatMessageLocal(...)` 为真则走 `getChatMessageLocal(...)`，否则回落 `CodeAssistClient.GetChatMessage(...)`；而 `getChatMessageLocal (0x1018452f0)` 当前只闭环到 `GetToolFormatter` / `UpdateGetChatMessageRequestWithToolFormatter(...)` 与 BYOM 保护分支，仍未见 `systemPromptCacheOptions (+0x80)` 的直接写入。再往下看生成的 Connect client 后，`api_server_go_proto_connect.(*apiServerServiceClient).GetChatMessage (0x101540450)` 与 `GetStreamingModelAPITextCompletion (0x1015404c0)` **都**只是 `CallServerStream(...)` wrapper；结合 `getChatMessageLocal` 链路里只看到对现成 `GetChatMessageRequest` 做 tool formatter 改写、没看到新建 `GetStreamingModelAPITextCompletionRequest`，当前更强的静态解释是：local path 更像直接复用上游传入的 `api_server_pb.GetChatMessageRequest` 去做流式 `GetChatMessage`，而不是先转换成 `GetStreamingModelAPITextCompletionRequest`。这条“直接复用”的部分目前仍属基于多处定点结果的推断，不算最终闭环。因此现阶段更保守的说法是：`systemPromptCacheOptions` 确实存在于请求 schema，但它在主函数中是否由上游预先填好、还是只在少数 helper 中改写，仍待继续闭环。进一步沿 completion cache 主链下钻，`commandPromptCacheClient.getDocumentCacheState -> DocumentCacheState.RefreshCacheStateSync/Async -> getCachableContext` 当前也没有冒出独立 cache request message；`getCachableContext` 末尾同样是 `runtime_newobject(&DAT_108ad2080 = context_module_pb.ContextModuleResult)`，且只稳定写 `retrieved_cci_with_subranges/active_document/open_documents`。因此 command/completion 的“缓存上下文”在现阶段更像复用 `ContextModuleResult` 后再交给 `CumulativePromptHandler.SetPersistentCachedContext(...)`，而不是额外定义一份隐藏 request body。

**补充：** 上下文相关审计请求也已 descriptor 级落地，不要与 prompt cache 混淆：`RecordContextRefreshRequest = { metadata=1, refresh_reason=2, did_refresh=3, current_document_absolute_path=4, current_document_relative_path=5, current_document_workspace=6, current_chat_message_id=7, current_document_language=8, latency_ms=9, state_update_latency_ms=10, code_context_counts=11, timestamp=12, local_codebase_queries=13, context_module_stats_json=14, refresh_error=15 }`；`RecordPinnedContextRequest = { metadata=1, scope=2, previous_scope=3 }`；`RecordContextToPromptRequest = { metadata=1, prompt_user=2, chat_message_id=3, retrieved_code_context_item_metadata=4, latency_ms=5, timestamp=6, cortex_state=7, prompt_id=8 }`；`RecordChatRequest` 还额外挂 `cortex_trajectory_reference = 14`、`pinned_context = 15`。其中 `RetrievedCodeContextItemMetadata = { context_sources=1, context_type=2, scorer=3, score=4, provider_metadata=5, is_in_pinned_scope=6 }`，`ContextScope.items = 1`，而 `ContextRefreshReason = {0=UNSPECIFIED,1=AUTOCOMPLETE,2=CHAT,4=IDE_ACTION,5=CHAT_COMPLETION}`。这说明“上下文刷新 / 固定 / 入 prompt 的审计”是独立请求体，不是 `ChatStartMetadata` 或 `PromptCacheOptions` 的别名。这里又补出两条对象级负证据：`RecordChatRequest.Reset` 现可把 request type addr 钉到 `0x108b5b300`，但当前 type xref 只落在 generated `ApiServerService_RecordChat_Handler` 的服务端解码分配；`RetrievedCodeContextItemMetadata.Reset` 则对齐到 `0x108aa7980`，其 alloc xref 除自身 `Reset` 外只稳定命中 `shared.(*ContextModuleState).GetCodeContextItemsForSources` 与 `mquery.parseOpenAIJSON`。而后者当前又已能进一步拆成：`GetMQueryResponse.score_batches` 驱动 `score(+0x38)`，`GetMQueryResponse.scorer_name` 驱动 `scorer(+0x28/+0x30)`；`GetCodeContextItemsForSources` 则已能把 `runtime_makemap_small()` 的结果直接写进 `metadata.provider_metadata(+0x40)`，说明这颗字段当前至少有**空 map 初始化**。但新的 `mapassign` 模式扫描又补出更强负证据：在 `context_module / relevance / mquery / completion / language_server` 相关函数里，当前**零命中**“先读 `+0x40` 再调 `runtime_mapassign*`”这类窗口；而 `GetCodeContextItemsForSources` 里靠近 `metadata(+0x40)` 的那次 `runtime_mapassign_faststr` 也只是把 `{cci, metadata}` pair 塞进外层 node-path 聚合 map，不是往 `provider_metadata` 自身填键值。因此到这里为止，更稳的静态结论应改成：`provider_metadata(+0x40)` 在现有已命名主链里表现为**空 map 初始化、未见后续内容填充**。再结合 `GetCurrentContextModuleResultsForChatMessages` 当前对 `#0x48` 零命中、`GetSortedCodeContextItems` 当前仅命中 `sp+0x48` 栈槽 spill/reload，以及二进制里也未发现 `RecordContextToPrompt request:` 一类 client logging 字面量，这进一步支持：`pinned_context=15` 与 `is_in_pinned_scope=6` 虽然 schema 上真实存在，但对应的客户端/上游 builder 写链在当前静态结果里仍未闭环。定点结果还把“pinned scope 搜索/展示链”从这条 metadata 主链里再排除了一层：`PersistentContextModuleState.GetPinnedContextScope`、`ContextChangePinnedContext.GetPinnedScope`、`GetMentionedScope` 的当前 xref 仍都只剩 data ref；而真正做 scope-item 查询的是 `language_server.(*Server).GetMatchingContextScopeItems`，它本体当前更像 `CancelTokenManager.StartRequest -> getOpenFilesUris/getActiveFileUri -> workspace files/dirs -> MatchQueryStringWithPriority(ContextScopeItem)` 的独立检索 RPC，不是 `RetrievedCodeContextItemMetadata` builder。配套地，`shared.WorkspaceRelativePathsFromPathScopeItem` 的当前 code xref 也只稳定落在 `chat.pathScopeItemToDisplayString`，更像展示辅助，而不是 prompt / audit 组装链。进一步地，又补了一轮“先取 metadata 指针再写 `+0x48`”的模式扫描：在 `context_module / relevance / mquery / completion / language_server` 相关函数里，当前**零命中** `ldr/ldur xN,[...,#0x10/#0x18] -> str/strb ..., [xN,#0x48]` 这类间接写形态。因此到这里为止，`is_in_pinned_scope` 在当前二进制里更像**只有读链、未见成型写链**。

**继续把对象布局钉到 getter 偏移：** `RecordContextRefreshRequest` 现在可直接对应到 request 对象槽位：`metadata(+0x08)`、`refresh_reason(+0x10)`、`did_refresh(+0x14)`、`current_document_absolute_path(+0x18)`、`current_document_relative_path(+0x28)`、`current_document_workspace(+0x38)`、`current_chat_message_id(+0x48)`、`current_document_language(+0x58)`、`latency_ms(+0x60)`、`state_update_latency_ms(+0x68)`、`code_context_counts(+0x70)`、`timestamp(+0x78)`、`local_codebase_queries(+0x80..+0x98)`、`context_module_stats_json(+0x98)`、`refresh_error(+0xa8)`；`RecordContextToPromptRequest` 则是 `metadata(+0x08)`、`prompt_user(+0x10)`、`chat_message_id(+0x18)`、`retrieved_code_context_item_metadata(+0x28..+0x40)`、`latency_ms(+0x40)`、`timestamp(+0x48)`、`cortex_state(+0x50)`、`prompt_id(+0x58)`；`RecordPinnedContextRequest` 则是 `metadata(+0x08)`、`scope(+0x10)`、`previous_scope(+0x18)`。因此这些字段现在已经不只是 descriptor/tag 名称，而是**请求对象内存布局**级别的静态事实。这里再往对象类型本体补了一层：三者的 request type addr 现也可从 `Reset` 头部的 `adrp+add` 对齐出来——`RecordContextToPromptRequest = 0x108ad4600`、`RecordContextRefreshRequest = 0x108b84540`、`RecordPinnedContextRequest = 0x1089bfca0`。但这些 type addr 的当前 xref 只落在 generated service handler 的解码分配，尚未出现 client/business 侧 builder xref；因此对象布局虽然已清楚，**真实发送链仍未在当前静态命中**。`refresh_error(+0xa8)` 这颗字段当前也只能继续停在候选层：现有主链里，`RefreshContextForIdeAction` / `completionRefreshContextHelper` / `waitForResultChans` 的错误路径只稳定看到 `errutil.NewWithDepth` / `withstack_callers(2)` / `UploadToSentry*` 这套本地错误包装与上报，尚未看到把这些 error interface 写进 `RecordContextRefreshRequest` 的显式 request builder。

**顺手把 prompt 审计对象也钉到 getter 偏移：** `analytics_pb.RecordPromptRequest` 当前可直接对应为 `metadata(+0x08)`、`request(+0x10)`、`prompt_id(+0x18)`、`timestamp(+0x28)`、`ip(+0x30)`、`inference_address(+0x40)`、`provider_source(+0x50)`、`api_server_address(+0x58)`、`firstline_model(+0x68)`、`prompt_components(+0x70)`、`is_server_side_prompt(+0x78)`、`unified_prompt_components(+0x80)`、`cortex_trajectory_reference(+0x88)`；而 `prompt_pb.UnifiedPromptComponents` 的 getter 目前落到 `context_module_result(+0x08)`、`cortex_trajectory(+0x10)`、`command_intent_info(+0x18)`、`chat_messages(+0x20..+0x38)`、`code_diagnostics(+0x38..+0x50)`、`knowledge_base_groups(+0x50..+0x68)`。因此 prompt 审计层现在已可确认会单独携带 **上下文结果 / trajectory / 命令意图 / 聊天消息 / diagnostics / KB groups** 这组组件，而不只是单个 prompt 文本。`prompt_pb.CommandIntentInfo` 本体也已补到 getter 偏移：`selection(+0x08..+0x10)`、`instruction(+0x18..+0x20)`、`input_document(+0x28)`、`selection_start_line(+0x30)`、`selection_end_line(+0x38)`、`request_source(+0x78)`、`intellisense_prompt(+0x80..)`；后续 command/tab 路径里那条 `COMMAND_GENERATE(4)` / `COMMAND_EDIT(5)` fallback，正是直接在看 **`selection` 是否为空**。与此同时，telemetry 扩展里的 `CommandUsageMetadata` getter也已落地：`command(+0x20 oneof-string)`、`selection(+0x28 oneof-string)`、`request_source(+0x90, presence bit=@+0xac bit2)`、`prompt_id(+0x30 oneof-string)`、`completion_id(+0x38 oneof-string)`、`completion(+0x40 oneof-string)`、`command_prompt(+0x48 oneof-string)`、`provider_source(+0xa0, presence bit=@+0xac bit10)`、`prompt_components(+0x50)`、`supercomplete_trigger_condition(+0xa4, presence bit=@+0xac bit14)`。这意味着 telemetry 侧会**同时**保留 `selection` 与 `provider_source`，而不是只保留一个合并后的 route 标签。再往真正外发请求体看，`analytics_pb.RecordCommandUsageRequest` 的 getter 也已落地为：`command(+0x10..+0x20)`、`selection(+0x20..+0x30)`、`request_source(+0x30)`、`provider_source(+0x84)`、`command_prompt_components(+0x88)`、`supercomplete_trigger_condition(+0xa0)`；因此 `selection` 与 `provider_source` 并不是 telemetry-extension 层的临时中间态，而是**一直并列保留到最终 `RecordCommandUsageRequest`**。进一步地，`ShrinkPromptComponentsForTelemetry` 当前已能直接确认只被 `ApiServerClientV2.RecordCommandUsage` 与 `ApiServerClient.RecordCommandUsage` 调用；它会 clone 一份 `UnifiedPromptComponents`，然后至少做三类裁剪：`CommandIntentInfo.input_document(+0x28)` 走 `shrinkDocProto(...)`，并同步回写 `selection_start_line/+0x30` 与 `selection_end_line/+0x38`；`ContextModuleResult.active_document(+0x20)` 也走 `shrinkDocProto(...)`，`active_document_outline(+0x28)` 走 `shrinkDocumentOutline(...)`；`retrieved_cci_with_subranges(+0x08..+0x18)` 还会被按调用方给的 limit 截断，并继续向下遍历若干 nested map，把内部某个 `+0x18` 字符串槽位清空。也就是说，**`command_prompt_components` 不是 raw `UnifiedPromptComponents`，而是 telemetry-shrunken clone**。

**补充：** `RefreshContextForIdeActionRequest` 的 getter 偏移也已能直接落到 request 对象布局：`metadata(+0x08)`、`active_document(+0x10)`、`open_document_filepaths_migrate_me_to_uri(+0x18..+0x28)`、`open_document_uris(+0x30..+0x40)`、`other_documents(+0x48..+0x58)`、`workspace_paths_migrate_me_to_uri(+0x60..+0x70)`、`workspace_uris(+0x78..+0x88)`、`blocking(+0x90)`、`experiment_config(+0x98)`、`ide_action(+0xa0)`。配套 strings 里的 `IdeAction` enum 当前已见 `IDE_ACTION_UNSPECIFIED / SAVE / SELECTION_CHANGED / VISIBLE_RANGES_CHANGED / ACTIVE_EDITOR_CHANGED / STARTUP`；因此 `RefreshContextForIdeAction` 里传给 `computeChangeEvents(..., ..., request.ide_action == IDE_ACTION_SAVE, 4)` 的那一位，当前更像“按 SAVE 语义开启的位置/变更检查位”，不是 request 上另一颗独立布尔字段。

**再补一组排除型 getter：** `chat_pb.GetChatMessageRequest` 当前已能直接落到：`metadata(+0x08)`、`chat_messages(+0x10..+0x20)`、`active_document(+0x28)`、`open_document_uris(+0x30..+0x40)`、`workspace_uris(+0x48..+0x58)`、`active_selection(+0x60..+0x68)`、`context_inclusion_type(+0x70)`、`chat_model(+0x74)`、`system_prompt_override(+0x78..+0x80)`、`chat_model_name(+0x88..+0x90)`、`enterprise_chat_model_config(+0x98)`、`experiment_config(+0xa0)`、`open_document_paths_migrate_me_to_uris(+0xa8..+0xb8)`、`workspace_paths_migrate_me_to_uris(+0xc0..+0xd0)`；`api_server_pb.GetChatMessageRequest` 则是 `metadata(+0x08)`、`prompt(+0x10..+0x18)`、`chat_message_prompts(+0x20..+0x30)`、`use_internal_chat_model(+0x38)`、`internal_chat_model(+0x3c)`、`custom_model_info_override(+0x40)`、`request_type(+0x48)`、`configuration(+0x50)`、`experiment_config(+0x58)`、`tools(+0x60..+0x70)`、`tool_choice(+0x78)`、`system_prompt_cache_options(+0x80)`、`chat_model_name(+0x88..+0x90)`、`trajectory_reference(+0x98)`、`prompt_id(+0xa0..+0xa8)`、`provider_source(+0xb0)`、`language(+0xb4)`、`enable_ai_credits(+0xb8)`。因此在 `completionRefreshContextHelper` 里，那颗“会先 `proto.Clone(metadata)`、再直接消费 `active_document(+0x10)`”的 request-like 对象，当前**更像 `RefreshContextForIdeActionRequest` 这一前缀族**；而 reason=5 分支里那颗同时承载 `chat_messages` 与 model-name-like 字符串的对象，则**可以直接排除**为上述两种 `GetChatMessageRequest` 本体。

**再补一条枚举级排除：** strings 里现已直接出现 `ContextInclusionType` 的三档枚举名：`CONTEXT_INCLUSION_TYPE_UNSPECIFIED / INCLUDE / EXCLUDE`。因此这颗 enum 当前只支持 **0/1/2** 范围，和 `getBestScorer(...)` 分支里实际出现的 `2/3/6` 与 `1/7/default` 明显不匹配。也就是说，`shared.ChatContextConfig(+0x58)->+0x10` 那颗被传进 `getBestScorer(...)` 的枚举位，当前**不能**直接命名成 `chat_pb.GetChatMessageRequest.context_inclusion_type`。

**再补一个候选排除：** `eval_pb.InferData` 当前 getter 偏移已能直接落到：`split_document(+0x08)`、`completions_request(+0x10)`、`get_streaming_model_api_text_completion_request(+0x18)`、`context_data(+0x20..+0x30)`、`oracle_context_data(+0x38..+0x48)`、`tags(+0x50..+0x60)`、`completions(+0x68..+0x78)`、`completion_protos(+0x80..+0x90)`、`completion_error(+0x98..+0xa0)`、`deletion_start(+0xa8)`、`deletion_end(+0xac)`、`deletion_start_char(+0xb0)`、`inline_fim_deletion_end_char(+0xb4)`、`trailing_whitespace(+0xb8..+0xc0)`、`chat_messages(+0xc8..+0xd8)`、`system_prompt(+0xe0..+0xe8)`、`instruction_data(+0xf0)`、`log_probs(+0xf8..+0x108)`。因此它同样**对不上** reason=5 路径里那颗对象的使用形状：后者当前是在同一对象上直接消费 `chat_messages` 与 `+0x60/+0x68` 的 model-name-like 字符串，而 `InferData.chat_messages` 落在 `+0xc8..+0xd8`，`+0x60` 一带只是 `tags`。所以这颗未命名对象目前也可继续排除为 `eval_pb.InferData`。

**再补一条高优先候选：** 结合 `GetCurrentContextModuleResultsForChatMessages` 当前直接读取 `ChatContextConfig(+0x58)->+0x10` 去做 allowlist/scorer 选择，以及 `GetActiveDocumentPrompts` 明确拿 `GetModelInfoFromNameWithFallback(...)` 的返回值做实参、并在 callee 内命中 `+0x0c` / `+0x28` 这两处 `ModelInfo`-风格偏移，当前最值得优先怀疑的已经不是一般“chat config 子对象”，而是：**`shared.ChatContextConfig(+0x58)` 很可能持有 `*codeium_common_pb.ModelInfo`（或等价模型配置包装）**。这还不是最终闭环命名，但已经比“未命名 model-bearing object”明显更窄。

**再补一条 feature-flag 精确命名：** `GetActiveDocumentPrompts` 当前在 `model_features(+0x28)` 非空时继续读取其中一颗 `+0x0d` 的布尔位参与 prompt 模板分支；而 `ModelFeatures` getter 偏移表现已可顺次落成：`+0x08=SupportsContextTokens`、`+0x09=RequiresInstructTags`、`+0x0a=RequiresFimContext`、`+0x0b=RequiresContextSnippetPrefix`、`+0x0c=RequiresContextRelevanceTags`、`+0x0d=RequiresLlama3Tokens`、`+0x0e=ZeroShotCapable`、`+0x0f=RequiresAutocompleteAsCommand`、`+0x10=SupportsCursorAwareSupercomplete`、`+0x20=SupportsToolCalls`、`+0x22=SupportsCumulativeContext`。因此这颗参与 `GetActiveDocumentPrompts` 分支的未知位，当前已经可以精确收紧为 **`requires_llama3_tokens`**。

**再补一条顶层字段纠偏：** 当前还需要明确区分两颗不同的 `+0x10`。`ChatContextConfig(+0x58)->+0x10` 仍更像模型侧枚举；但 `BuildPrompt -> ConstructCumulativePrompt -> BuildTrajectoryFromContext` 这条链现在又直接补出了 **顶层** `ChatContextConfig(+0x10)` 与 `(+0x20)`：前者会在 `BuildPrompt` 里作为 `FetchCachedContextAndRefreshDecision(...)` 的非空 gate，并在 `BuildTrajectoryFromContext` 里被当作整数上限使用；后者则是传给 `getIncludableRangeForDocument(...)` 的 `float64` 比例，零值时回退到 `0.25`。因此当前更稳的拆分是：`ChatContextConfig` 至少同时携带 **顶层 document-range 配置 (`+0x10/+0x20`)** 与 **内嵌 model 配置 (`+0x58 -> *ModelInfo`)**，不要把这两层偏移混在一起。

**再补一条默认/覆盖关系：** `BuildTrajectoryFromContext(...)` 当前会先查 `GetDocumentInclusionMetadataFromTrajectory(...)` 产出的按文档 key 索引 map；只有 miss 时才回退到顶层 `ChatContextConfig(+0x10/+0x20)`。而 `GetDocumentInclusionMetadataFromTrajectory(...)` 当前可见会把 trajectory 项里一组 `+0x18/+0x1c` 的 uint 对追加进这张 map 的 value slice。因此就 schema/语义拆分而言，顶层 `+0x10/+0x20` 更像**默认 inclusion 配置**，trajectory map 才像**per-document override**。

**再补一条参数下界：** `getIncludableRangeForDocument(...)` 对整数 cap 当前直接做 `cap - 0x28` 检查，低于 `40` 会返回 sentinel 错误；ratio 零值回退 `0.25`。因此顶层 `ChatContextConfig(+0x10)` 现在不宜再写成泛泛“某个 int 配置”，而更像**最小 40 行起的 included-line budget**。


**补 `context_state` 持久化对象本体：** `NewContextModuleFromWorkspace` 里 `runtime_newobject(&DAT_1088ea860)` 这一项，现在已经能被地址反查直接钉成 `context_module_go_proto.PersistentContextModuleState`——`0x1088ea860` 当前唯一稳定参数引用就落在 `(*PersistentContextModuleState).Reset` (`0x100870270`) 上。配套 getter 也能给出至少两个真实字段偏移：`GetPinnedGuideline()` 直接读 `+0x08`，`GetPinnedContextScope()` 直接读 `+0x10`；配套 strings 还直接给出了 field tag：`pinned_guideline = 1`、`pinned_context_scope = 2`。因此，workspace 下那份固定文件名 `context_state` 当前至少可稳妥解释为一份 **`PersistentContextModuleState = { pinned_guideline=1, pinned_context_scope=2 }` protobuf**，里面明确包含这两类持久状态。需要注意的是：`NewContextModuleFromWorkspace` 里当前能稳定看到的是 `proto.Unmarshal(data, *PersistentContextModuleState)` 这一步；并且从 ARM64 现在还能进一步收紧为：`proto.Unmarshal` **成功分支会直接返回新建好的 context module**，在该函数窗口里没有再出现对这份 `PersistentContextModuleState` 的 getter、字段搬运或 apply 调用。配套的 caller/xref 负证据也一致：`GetPinnedGuideline` / `GetPinnedContextScope` 当前都只有 descriptor/runtime data refs，没有业务侧 direct caller；而 `ContextChangePinnedContext` / `ContextChangePinnedGuideline` 及其 payload getter 当前也同样只有 data refs，`NewContextModule` handlerMap 里也未见 `6/7` 对应 handler 注册。继续往保存侧追，`proto_saver` 包当前已命名的 `DiskSaver` 泛型实例只稳定出现 `ImplicitTrajectory` / `Trajectory`；generic `DiskSaver[go.shape.*uint8].Save` (`0x10199d780`) 的业务 direct caller 也只落在 `language_server.(*Server).CreateReplayWorkspace`，并可见 `ReadTrajectoryFromBigQuery -> BranchFromTrajectoryAtIndex -> replayDownloadPath -> DiskSaver.Save` 这条 replay 导出链。因此到现阶段为止，**仍没有** `PersistentContextModuleState -> proto.Marshal / DiskSaver.Save / WriteFile` 这类保存链证据；`context_state` 更像是**被读取并尝试反序列化，但在 `NewContextModuleFromWorkspace` 这条主路径里没有显式回灌使用，且写回链也尚未静态出现**。

**补充（当前修正）：** `ContextChangeType` 现在已能从两条静态证据对齐：一方面 `ContextModule.NewContextModule` (`0x10151b420`) 实际把 `ActiveNodeChangeHandler` 注册进 change-handler map 的 key 写成 `9`；另一方面，Ghidra 直接扫到的 raw descriptor 文本也明确给出 `CONTEXT_CHANGE_TYPE_ACTIVE_NODE\020\t`，并紧跟保留段 `"\004\010\010\020\010`。因此当前更稳的枚举落点应改成：`0=UNSPECIFIED`、`1=ACTIVE_DOCUMENT`、`2=CURSOR_POSITION`、`3=CHAT_MESSAGE_RECEIVED`、`4=OPEN_DOCUMENTS`、`5=ORACLE_ITEMS`、`6=PINNED_CONTEXT`、`7=PINNED_GUIDELINE`、`9=ACTIVE_NODE`，其中 **`8` 是显式保留值**，不是 `ACTIVE_NODE`。

**继续把 `ContextChangeEvent` / payload schema 收紧：** `ContextChangeEvent` 自身现在也能按 getter 序列完整排布：`GetContextChangeEvent` 直接返回 `+0x08` 的 raw oneof pair；随后 8 个 oneof getter 依次是 `GetContextChangeActiveDocument / CursorPosition / ChatMessageReceived / OpenDocuments / OracleItems / PinnedContext / PinnedGuideline / ActiveNode`；`GetContextRefreshReason(+0x18)` 则直接返回 `ContextRefreshReason`。配套 payload getter目前已能进一步落地到：`ContextChangeActiveDocument.document(+0x08)`、`ContextChangeCursorPosition.document(+0x08)`、`ContextChangeChatMessageReceived.chat_messages(+0x08..+0x18)`、`ContextChangeOpenDocuments.other_open_documents(+0x08..+0x18)`、`ContextChangeOracleItems.oracle_items(+0x08..+0x18)`、`ContextChangePinnedContext.scope(+0x08 raw oneof pair)` / `GetPinnedScope` / `GetMentionedScope`、`ContextChangePinnedGuideline.guideline(+0x08)`、`ContextChangeActiveNode.active_node(+0x08)` / `document(+0x10)` / `actual_node_change(+0x18)`。其中 `actual_node_change` 还能从 raw descriptor 文本直接再收一层：字段编码是 `... actual_node_change ... (\010) ...`，也就是 **`bool`**，不是先前一度怀疑的 enum/int32；同时，`checkPositionChange` 的静态链也把这颗 bool 的生产语义补硬了：它会在 `shared.GetNodePath(...)` 比较后构造 `ContextChangeActiveNode{ active_node, document, actual_node_change }` 并写入 `9(ACTIVE_NODE)`。`ContextChangeChatMessageReceived` 这边也补出了一层创建侧事实：`computeChangeEvents` 当前只有在 `chat_messages` slice 非空、且最后一条消息 payload tag 命中 intent (`PTR_DAT_107964b20`) 时，才会创建 `ContextChangeChatMessageReceived` 并写入 `3(CHAT_MESSAGE_RECEIVED)`；创建时打进去的是**当前整段 `chat_messages` slice**，后续 `ChatMessageReceivedChangeHandler` 再只取最后一条 intent message 消费。与此同时，raw descriptor 也把 `ContextChangeActiveNode.active_node` 的真实类型钉成了 `codeium_common_pb.CodeContextItem`；这一层的 schema 现已可直接展开为：`absolute_path_migrate_me_to_uri=1`、`workspace_paths=2`、`node_name=3`、`node_lineage=4`、`start_line=5`、`end_line=6`、`context_type=7`、`language=10`、`snippet_by_type=11`、`start_col=12`、`end_col=13`、`repo_info=14`、`file_content_hash=15`、`absolute_uri=16`。配套的 `CodeContextType` 也已能从二进制 descriptor / JS bundle 直接对齐到：`0=UNSPECIFIED`、`1=FUNCTION`、`2=CLASS`、`3=IMPORT`、`4=NAIVE_LINECHUNK`、`5=REFERENCE_FUNCTION`、`6=REFERENCE_CLASS`、`7=FILE`、`8=TERMINAL`；`CodeContextSource` 则是 `0=UNSPECIFIED`、`1=OPEN_DOCS`、`2=SEARCH_RESULT`、`3=IMPORT`、`4=LOCAL_DIRECTORY`、`5=LAST_ACTIVE_DOC`、`6=ORACLE_ITEMS`、`7=PINNED_CONTEXT`、`8=RESEARCH_STATE`、`9=GROUND_TRUTH_PLAN_EDIT`、`10=COMMIT_GRAPH`。**更关键的纠偏是：** `ActiveNodeChangeHandler` 里那条 `4/5` 分叉现已能由 ARM64 + getter 双证据直接改判为**读取 `ContextChangeEvent.context_refresh_reason(+0x18)` 后，按 `refresh_reason == 4` 与否在两段 Go string 之间切换**，而不是比较 `CodeContextItem.context_type`。当前可直接读到的字面量是：`==4` 时走 `"visit"`（长度 5），否则走 `"edit"`（长度 4）；这对 string 随后被传进 `updateActivityHistory(...)`，再与固定类别 `"file"` / `"node"` 一起写入 `ActivityHistoryIndex.Add(...)`。因此这里描述的其实是 **activity label** 的选择逻辑，不是 `CodeContextType` 的二选一。`ContextChangeCursorPosition` 则仍**没有**另一组独立平铺的 line/column 字段 getter；位置语义更像包在 document proto 里，交由下游 `document.UntrustedDocumentAndPositionFromProto(...)` 一次性还原。

**把 `RecordContextRefreshRequest` 的 field tag 语义也再收紧一层：** strings 里已直接出现 `local_codebase_queries = protobuf:"bytes,13,rep,..."`，说明它就是 `repeated string`；`context_module_stats_json = protobuf:"bytes,14,opt,..."`，说明它本身是单个 JSON string；`code_context_counts = protobuf:"bytes,11,rep,... protobuf_key:"bytes,1,opt,name=key" protobuf_val:"varint,2,opt,name=value""`，说明 request 级 `code_context_counts` 不是 enum-key map，而是**string-key / 64-bit varint-value** 的 protobuf map。配套地，`shared.(*ContextModuleState).GetContextItemCountBySource` 当前会锁住内部 state map，并用 `runtime_mapassign_fast32(...)` 重新拷出一份 **int32-key** 的计数 map；因此后续匿名 builder 若要填 `RecordContextRefreshRequest.code_context_counts`，中间还必须做一次 **source enum/int32 -> string key** 的归一化，不能是零拷贝直塞。对 `CodeContextSource.String` (`0x10071c790`) 的反编译还显示，它内部直接走 `protoimpl.Export_EnumStringOf(...)`；因此如果未来匿名 builder 复用这条路径，产出的 key 会是 **proto enum 的 canonical 名称**，不是额外自定义 label。但当前业务 xref 仍只落在 `relevance.(*weightedBagOfWords).maybeSourceWeightScore` 与 `change_event.UpdateCodeContextItemsForProviders.func1`（错误日志）两处，尚不能把它直接等同为 `code_context_counts` 的最终组装点。与此同时，`local_codebase_queries` 这一颗字段现在也能继续收紧上游来源：`shared.BuildQueriesFromDocument` 当前 direct caller 只稳定落 `llm.getActiveDocumentPromptHelper`、`ContextModule.completionRefreshContextHelper` 与 `ContextModule.RefreshContextForIdeAction` 三处；而 `CodebaseQueryMap.GetAllQueries / GetQueriesForSources` 当前只见自跳/data ref，没有新的业务 xref。更关键的是，`CodebaseQueryMap.GetAllQueries` 现在已经可直接看成**聚合并 `sort.Strings` 的 query-text 导出器**，`GetQueriesForSources` 也是按 source 切片拼接同一类元素类型 `&DAT_1083dfd60`；但 `BuildQueriesFromDocument` 的下游 caller 当前又会把返回元素先当作指针项再解其 `+0x8/+0x10` 文本字段，因此到当前为止，更稳的表述应是：它产出的是**有序 query 条目切片**，其中至少携带可直接转成字符串的 query 文本；若后续 `local_codebase_queries` 真有写链，当前最值得优先怀疑的来源仍是 **`BuildQueriesFromDocument` 返回的这组有序 query 条目**，而不是经 `CodebaseQueryMap` getter 显式中转。

**还能把 `context_module_stats_json` 可能承载的 schema 展开到 getter 级：** `ContextModuleStats = { context_module_state_stats(+0x08), code_context_item_index_stats(+0x10), get_stats_latency_ms(+0x18), context_module_age_s(+0x20) }`；其中 `ContextModuleStateStats = { cci_per_source_bytes(+0x08), active_document_bytes(+0x10), other_open_documents_bytes(+0x18) }`，`CodeContextItemIndexStats = { all_ccis_bytes(+0x08), num_ccis_tracked(+0x10), term_frequency_map_bytes(+0x18), num_terms_tracked(+0x20), file_to_cci_map_bytes(+0x28), num_files_tracked(+0x30), last_modified_bytes(+0x38), hash_map_bytes(+0x40) }`。因此即便当前还没钉到真正的 JSON marshal 点，`context_module_stats_json` 一旦被填，高置信度也会携带**上下文状态占用字节、活动/其他文档体量、以及 CCI index 的字节/条目规模**这一组容量统计。再结合三条 wrapper 的寄存器传参，`RefreshContextForAutocomplete` (`0x10151cbd0`) 与 `RefreshContextForCacheWithDocument` (`0x10151cc50`) 都会把常量 `1` 塞进 `completionRefreshContextHelper`，而 `RefreshContextForChatCompletions` (`0x10151cce0`) 会塞 `5`；结合 `ContextRefreshReason = {1=AUTOCOMPLETE,5=CHAT_COMPLETION}`，这说明“cache with document” 并没有独立的 refresh reason，更像 autocomplete 刷新路径上强制打开额外 flag、并透传一个 document override 的特例包装。新的 type-xref 还把这条候选进一步压低了：`ContextModuleStats.Reset -> type 0x108a31700` 当前除 `Reset` 自身的 `runtime_wbZero` 参数外 **没有**新的业务 xref；而 `GetContextModuleStateStats` 这类 getter 也仍只见 data ref。结合 `GetContextItemCountBySource` 目前也只剩自跳/data、没有外部业务 caller，当前更稳的静态解释应升级为：**`context_module_stats_json` / `code_context_counts` 虽然 schema 与候选数据源都已清楚，但它们在当前二进制里仍未闭环到可见 builder。**
**再补一层 direct-call 负证据：** 对 `GetContextItemCountBySource` (`0x100afa470`)、`RecordContextRefreshRequest.GetLocalCodebaseQueries` (`0x100911370`)、`RecordContextRefreshRequest.GetContextModuleStatsJson` (`0x1009113a0`) 与 `ContextModuleStats.ProtoReflect` (`0x10086fc60`) 做 `otool -tvV` 全文直扫后，当前都没有新的业务侧 `bl` 命中。也就是说，现阶段不仅没钉到 `code_context_counts` / `context_module_stats_json` 的最终写点，连“某个命名清晰的 builder 直接以这些 getter / helper 为入口”这一层正证据也还不存在。
**再补一层更机械的排除：** 当前已知 `runtime.mapassign_faststr = 0x10000bff0`。对原始反汇编全文检索 `bl 0x10000bff0` 后，在 `0x10151xxxx` / `0x100afxxxx` 这一段上下文模块主链里没有新增命中；换言之，`completionRefreshContextHelper` / `waitForResultChans` / `GetContextItemCountBySource` 这些目前最可疑的函数窗口里，仍未看到 request 级 **string-key map** 的直接组装。

**第 34 轮进一步钉死：** `GetChatMessageRequest` getter 偏移当前已可直接对应：`metadata(+0x08)`、`prompt(+0x10)`、`chatMessagePrompts(+0x20)`、`useInternalChatModel(+0x38)`、`internalChatModel(+0x3c)`、`customModelInfoOverride(+0x40)`、`requestType(+0x48)`、`configuration(+0x50)`、`experimentConfig(+0x58)`、`tools(+0x60)`、`toolChoice(+0x78)`、`systemPromptCacheOptions(+0x80)`、`chatModelName(+0x88)`、`trajectoryReference(+0x98)`、`promptId(+0xa0)`、`providerSource(+0xb0)`、`language(+0xb4)`、`enableAiCredits(+0xb8)`。这也反向说明：这里的 `+0x80` 现在已经能精确指到请求级 `systemPromptCacheOptions`，不再只是“某个后段字段”的宽泛猜测。

**构造点补充：** `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy (0x1014e2940)`、`mquery.SubmitExternalCompletionRequest (0x1013b35f0)`、`IntentHandler.buildChatMessageRequest (0x101872120)` 都直接 `runtime_newobject(&DAT_108bd93c0)`；而前文已钉死 `DAT_108bd93c0 = api_server_pb.GetChatMessageRequest`。其中 `mquery` 路径可见写入 `metadata/prompt/chatMessagePrompts/internalChatModel/requestType(+0x48=8)/configuration`，`IntentHandler` 可见写入 `metadata/prompt/chatMessagePrompts/internalChatModel/configuration`；在这些更近的 constructor 窗口里仍未见 `systemPromptCacheOptions(+0x80)` 写入，因此“schema 中存在该字段”与“当前主链已稳定赋值”仍要分开表述。顺带一提，当前 getter 也更支持 `trajectoryReference` 是指针槽位、`providerSource`/`language` 是 int32/enum 槽位，不宜再按纯字符串臆测。

**继续收紧相邻后段字段：** `getChatMessageLocal (0x1018452f0)` 的核心搬运段也能直接对齐：它从源对象只读取 `+0x08..+0x78`，刚好覆盖 `GetChatMessageRequest` 的低位字段直到 `toolChoice`；而 `chatModelName(+0x88)`、`trajectoryReference(+0x98)`、`promptId(+0xa0)`、`providerSource(+0xb0)`、`language(+0xb4)`、`enableAiCredits(+0xb8)` 在当前窗口里都**没有**被读取。换句话说，这些字段现在仍应归到“getter/布局已确认，但主链显式消费未闭环”的一侧；至少在 local path 这层 wrapper 里，它们不是已确认会被转发的核心请求位。

**第 44 轮补充：** `PromptCacheOptions` 的近端赋值链现在已经不是 schema 层猜测。`generator.setCacheBreakpoint (0x1013fec50)` 会直接 `newobject(&DAT_108824c20)`、写 `type(+0x08)=1`，再把对象挂到目标 `ChatMessagePrompt(+0x60)`；`CumulativePromptHandler.SetPersistentCachedContext (0x101521f40)` 与 `FetchCachedContextAndRefreshDecision (0x101522500)` 也都会确保“最后一个 prompt”的 `+0x60` 非空，并把 `type` 置为 `1`。结合 `CacheControlType` 枚举，这里的 `1` 现可直接解释为 `EPHEMERAL`。因此，当前已能**直接确认**的是 **per-prompt** `chat_pb.ChatMessagePrompt.prompt_cache_options` 会被真实写入，而不是只停留在字段定义。

**response 侧补充：** 前文已把 `DAT_1089c13a0` 钉到 `cortex_pb.CacheBreakpointMetadata`；`getSystemPromptCacheMetadata (0x1013feeb0)` 会对 system prompt 文本及 prompt 列表做 `proto.Marshal + FNV` 风格校验并返回 `CacheBreakpointMetadata`。`requestBuilder.buildRequest (0x1013fdb90)` 则会先走 `setCacheControlForMessages(...)`，再调用 `getSystemPromptCacheMetadata(...)`，随后把 `cacheBreakpoints` slice 与 `systemPromptCache` 写进一个**高置信度可解释为 `ChatStartMetadata`** 的中间对象（字段布局表现为 `cacheBreakpoints(+0x38/+0x40/+0x48)`、`systemPromptCache(+0x50)`）。这进一步说明：当前真正闭环的是“**per-prompt `promptCacheOptions` + response 侧 `ChatStartMetadata/CacheBreakpointMetadata`**”这条链，而**不是** request 级 `systemPromptCacheOptions` 已有稳定主赋值。

**第 45 轮继续收紧：** `ChatStartMetadata` / `CacheBreakpointMetadata` / `CacheRequestOptions` 的 getter 偏移现在也已可直接落地：`CacheBreakpointMetadata.index(+0x08)`、`options(+0x10)`、`contentChecksum(+0x18)`；`CacheRequestOptions.enabled(+0x08)`、`cacheBreakpointIndices(+0x10)`；`ChatStartMetadata.createdAt(+0x08)`、`startStepIndex(+0x10)`、`checkpointIndex(+0x14)`、`stepsCoveredByCheckpoint(+0x18)`、`latestStableMessageIndex(+0x30)`、`cacheBreakpoints(+0x38)`、`systemPromptCache(+0x50)`、`timeSinceLastInvocation(+0x58)`、`cacheRequest(+0x60)`、`contextWindowMetadata(+0x68)`。再结合 `ChatModelMetadata.GetChatStartMetadata` 直接读 `+0x80`，现在 `requestBuilder.buildRequest` 里那段 `+0x38/+0x40/+0x48/+0x50` 写入已经可以从“高置信推断”进一步收紧为：**它确实是在组装 `ChatStartMetadata`**。

**桥接逻辑补充：** `setCacheControlForMessages (0x1013fe7c0)` 现在也能读清主分支：如果传入的 `ChatStartMetadata.cacheRequest.enabled` 为真，就遍历 `cacheRequest.cacheBreakpointIndices`，逐个调用 `setCacheBreakpoint(...)` 生成返回 slice；如果没有显式 `cacheRequest`，则会退回读取 `latestStableMessageIndex(+0x30)` 来自动生成断点。这说明 `ChatStartMetadata` 不是只用于 response 展示，它还会反过来影响**下一次请求**里哪些 `ChatMessagePrompt` 会被打上 `promptCacheOptions(type=EPHEMERAL)`。

**第 46 轮继续收紧：** `ContextWindowMetadata` 现在也已从 symbol + getter + struct tag 三条证据合并落地：`estimatedTokensUsed(+0x08)` 对应 `estimated_tokens_used = 1`，`truncationReason(+0x0c)` 对应 `truncation_reason = 2`，可见标签至少包括 `TRUNCATION_REASON_UNSPECIFIED`、`TRUNCATION_REASON_PROMPT_CACHE_TTL_EXPIRED`、`TRUNCATION_REASON_MAX_TOKEN_LIMIT`。但在当前 `requestBuilder.buildRequest` 可见窗口里，已明确写入的是 `ChatStartMetadata.cacheBreakpoints(+0x38)` 与 `systemPromptCache(+0x50)`；`timeSinceLastInvocation(+0x58)` / `cacheRequest(+0x60)` / `contextWindowMetadata(+0x68)` 当前**未见稳定显式写入**，因此不宜把这些字段当作每次都会下发的必填元数据。

**request 级缓存再收紧：** 当前 recovered xref 里，`api_server_pb.GetChatMessageRequest.GetSystemPromptCacheOptions` (`0x10090f8a0`) 与 `GetStreamingModelAPITextCompletionRequest.GetSystemPromptCacheOptions` (`0x100910000`) 都**没有新的稳定 caller**；而 `PromptCacheOptions` runtime type (`DAT_108824c20`) 的直接 xref 仍只落在 `setCacheBreakpoint` / `requestBuilder.buildRequest` / `PromptCacheOptions.Reset` / 两个 cumulative prompt handler。再结合 `UpdateGetChatMessageRequestWithToolFormatter (0x100a5ac90)` 当前可见窗口里只触及 `+0x60..+0x78` 的 tool 相关相邻区域、仍未见 `+0x80`，现在更稳的静态读法是：**request 级 `systemPromptCacheOptions` 仍偏 schema/透传位，主链闭环仍然落在 per-prompt `promptCacheOptions` 与 response 侧 `ChatStartMetadata`。**

**再补一层：当前能静态还原的 API Server 请求骨架（字段名已确认，字段号多数待进一步钉死）**
- `api_server_pb.GetChatMessageRequest`: `metadata`, `prompt`, `chatMessagePrompts`, `useInternalChatModel`, `internalChatModel`, `customModelInfoOverride`, `requestType`, `configuration`, `experimentConfig`, `tools`, `toolChoice`, `systemPromptCacheOptions`, `chatModelName`, `trajectoryReference`, `promptId`, `providerSource`, `language`, `enableAiCredits`, `modelName`, `disableParallelToolCalls`, `cascadeId`
- `api_server_pb.GetStreamingModelAPITextCompletionRequest`: `metadata`, `model`, `systemPrompt`, `systemPromptCacheOptions`, `chatMessagePrompts`, `completionConfiguration`, `requestType`, `overrideModelInfo`
- `language_server_pb.GetCompletionsRequest`: `metadata`, `document`, `editorOptions`, `otherDocuments`, `mockResponseData`, `disableCache`, `oracleItems`, `modelName`, `requestedModelId`, `multilineConfig`, `experimentConfig`
- `codeium_common_pb.CompletionConfiguration`: `numCompletions`, `maxTokens`, `maxNewlines`, `minLogProbability`, `temperature`, `firstTemperature`, `topK`, `topP`, `stopPatterns`, `seed`, `fimEotProbThreshold`, `useFimEotThreshold`, `doNotScoreStopTokens`, `sqrtLenNormalizedLogProbScore`, `lastMessageIsPartial`, `returnLogprob`, `disableParallelToolCalls`
- `codeium_common_pb.CompletionsRequest`: `configuration`, `prompt`, `serializedPrompt`, `contextPrompt`, `uid`, `promptElementRanges`, `promptElementKindInfos`, `promptLatencyMs`, `promptStageLatencies`, `numTokenizedBytes`, `editorLanguage`, `language`, `absolutePathUriForTelemetry`, `relativePathForTelemetry`, `workspaceUriForTelemetry`, `experimentFeaturesJson`, `experimentVariantJson`, `model`, `hasLineSuffix`, `shouldInlineFim`, `repository`, `modelTag`, `experimentTags`, `evalSuffix`, `promptAnnotationRanges`, `supportsPackedStreamingCompletionMaps`

> 注意：二进制里同时存在 `exa.chat_pb.GetChatMessageRequest` 与 `exa.api_server_pb.GetChatMessageRequest` 两个同名消息；当前 RPC / 服务调用侧看的主要是 `api_server_pb` 这套。

> 补充：Tab/补全本地链路里的 `buildCompletionsRequest` 当前更像把 `language_server_pb.GetCompletionsRequest` 转成下游 `codeium_common_pb.CompletionsRequest + CompletionConfiguration`。其中上游 `disableCache` 已确认被 builder 读取，但下游对象当前未见同名字段，因此它更像转换阶段的控制位，而不是同名透传字段。

---

## 5b. 二级端点 Proto Schemas（从 getter 方法 + struct tags 还原）

Proto 描述符提取（raw + gzip）均失败——Blaze 构建使用非标准 proto 存储。以下从 Go getter 方法名 + protobuf struct tags 交叉比对还原。

### 5b.1 v1internal.GenerateCodeRequest

```protobuf
message GenerateCodeRequest {
  string project = 1;                    // bytes,1,opt
  string request_id = 2;                 // bytes,2,opt
  IDEContext ide_context = 3;            // bytes,3,opt
  ClientMetadata metadata = 4;          // bytes,4,opt
  bool enable_prompt_enhancement = 5;   // varint,5,opt
  oneof tier_source {
    string tier_id = 6;
  }
}
```

端点：`/v1internal:generateCode` (HTTP POST)

### 5b.2 v1internal.CompleteCodeRequest

```protobuf
message CompleteCodeRequest {
  string project = 1;                    // bytes,1,opt
  // field 2 保留
  string request_id = 3;                 // bytes,3,opt（已确认）
  ClientMetadata metadata = 4;          // bytes,4,opt
  IDEContext ide_context = 5;            // bytes,5,opt
  UserContext user_context = 6;          // bytes,6,opt
  bool enable_prompt_enhancement = 7;   // varint,7,opt
  oneof tier_source {
    string tier_id = 8;                  // bytes,8,opt,oneof
  }
}
```

端点：`/v1internal:completeCode` (HTTP POST)，gRPC: `/google.cloud.aiplatform.master.PredictionService/CompleteCode`

> 说明：不同消息的 `request_id` 字段号并不相同（如 `GenerateCode=2`、`CompleteCode=3`、`GenerateChat=2`），但不要再从 field 号反推生成策略；生成规则统一以 `docs/02-authentication.md` 第 9 节为准。

### 5b.3 aiplatform.master.CompleteCodeRequest/Response

```protobuf
message CompleteCodeRequest {
  string model = 1;
  repeated string prompts = 2;
  CompletionConfig completion_config = 3;
}

message CompleteCodeResponse {
  repeated Candidate candidates = ?;
  string model = ?;
  string model_display_name = ?;
  string model_version_id = ?;
  string deployed_model_id = ?;
  Metadata metadata = ?;

  message Metadata {
    repeated TokenMetadata token_metadata = ?;
  }
}
```

### 5b.4 v1internal.InternalAtomicAgenticChatRequest

```protobuf
message InternalAtomicAgenticChatRequest {
  string project = 1;
  string request_id = 2;
  string user_message = 3;              // bytes,3,opt
  repeated ChatMessage history = 4;     // bytes,4,rep
  IDEContext ide_context = 5;            // bytes,5,opt
  ClientMetadata metadata = 6;          // bytes,6,opt
  bool enable_prompt_enhancement = 7;   // varint,7,opt
  repeated ToolDefinition tool_definitions = 8;  // bytes,8,rep
}
```

端点：`/google.internal.cloud.code.v1internal.CloudCode/InternalAtomicAgenticChat`

### 5b.5 v1internal.GenerateChatRequest（raw descriptor 已确认）

```protobuf
message GenerateChatRequest {
  string project = 1;
  string request_id = 2;
  string user_message = 3;
  repeated ChatMessage history = 4;
  IDEContext ide_context = 5;
  ClientMetadata metadata = 6;
  bool enable_prompt_enhancement = 7;
  YieldInfo yield_info = 8;
  GenerateChatRequest.YieldedUserInput yielded_user_input = 9;
  optional RetryDetails retry_details = 10;
  repeated google.cloud.aiplatform.master.FunctionDeclaration function_declarations = 11;
  optional bool include_thinking_summaries = 12;
  optional string tier_id = 13;
  optional string model_config_id = 14;
  optional string user_prompt_id = 15;
}
```

**关键修正：**
- `request_id` 是 field `2`，不是旧文档里残留过的 field `1`
- `user_prompt_id` 是 field `15`，不是旧文档里的 field `5`
- field `10-13` 不是 `model_id/request_type/user_context/conversation_id`
- `metadata` / `ide_context` / `enable_prompt_enhancement` 的编号分别是 `6 / 5 / 7`

### 5b.6 PromptTemplaterType 枚举

```protobuf
enum PromptTemplaterType {
  PROMPT_TEMPLATER_TYPE_UNSPECIFIED = 0;
  PROMPT_TEMPLATER_TYPE_LLAMA_2 = 1;
  PROMPT_TEMPLATER_TYPE_LLAMA_3 = 2;
  PROMPT_TEMPLATER_TYPE_CHATML = 3;
  PROMPT_TEMPLATER_TYPE_CHAT_TRANSCRIPT = 4;
  PROMPT_TEMPLATER_TYPE_DEEPSEEK_V2 = 5;
  PROMPT_TEMPLATER_TYPE_DEEPSEEK_V3 = 6;
}
```

来自 `exa.codeium_common_pb`。每个模型通过 `ModelInfo.GetPromptTemplaterType` 关联一个 templater 类型。

### 5b.7 ProviderSource（静态纠偏）

当前已同时确认 protobuf 真枚举和 builder 内部 action-label 表：

- `ProviderSource` 真枚举（来自 `codeium_common.proto` raw descriptor）：
  - `0=PROVIDER_SOURCE_UNSPECIFIED`
  - `1=PROVIDER_SOURCE_AUTOCOMPLETE`
  - `4=PROVIDER_SOURCE_COMMAND_GENERATE`
  - `5=PROVIDER_SOURCE_COMMAND_EDIT`
  - `6=PROVIDER_SOURCE_SUPERCOMPLETE`
  - `7=PROVIDER_SOURCE_COMMAND_PLAN`
  - `9=PROVIDER_SOURCE_FAST_APPLY`
  - `10=PROVIDER_SOURCE_COMMAND_TERMINAL`
  - `11=PROVIDER_SOURCE_TAB_JUMP`
  - `12=PROVIDER_SOURCE_CASCADE`
- `codeassistclient.map.init.1 -> DAT_108eb3ec8`（builder 内部 action-label 表）：
  - `1=autocomplete`
  - `4=command_generate`
  - `5=command_edit`
  - `6=tab`
  - `7=command_plan`
  - `9=fast_apply`
  - `10=command_terminal`
  - `11=tab_jump`
  - `12=agent_code_tracker`

结论：
- `ProviderSource` 与 `DAT_108eb3ec8` 不是一一同名映射，只是共用高度重叠的键空间。
- 冲突值已确认：
  - `ProviderSource(6)=SUPERCOMPLETE`，`DAT_108eb3ec8(6)=tab`
  - `ProviderSource(12)=CASCADE`，`DAT_108eb3ec8(12)=agent_code_tracker`
- `DAT_108eb3ec8` 是 **builder-internal action-label 表**，不是 protobuf `ProviderSource` 的直译表。
- `BuildGenerateContentRequest` 读取的是内部路由标签；server / request 侧 `ProviderSource.String(...)` 才返回 protobuf 真枚举名。

### 5b.8 CreditType 枚举（推导 — ⚠️ 已修正）

> **⚠️ 二次勘误**: 下方枚举名称 `CREDIT_TYPE_PROMPT` / `CREDIT_TYPE_FLOW` / `CREDIT_TYPE_FLEX` 是推测名，**二进制中不存在这些字符串**（仅发现 `CREDIT_REASON_UNSPECIFIED`）。若未来某条非当前 live 分支确实发送该字段，值**必须使用整数值**，不能使用字符串枚举名。
>
> **live 边界**: 当前 1.20.5 的 `streamGenerateContent` 请求体未观察到 `enabledCreditTypes`，因此这里是 schema/静态层说明，不是当前主链必发字段。

```protobuf
enum CreditType {
  // 0 = UNSPECIFIED (二进制中存在 CREDIT_REASON_UNSPECIFIED)
  // 1 = Prompt credits（补全/聊天）
  // 2 = Flow credits（Agent/flow）
  // 3 = Flex credits（付费弹性）— 推测，基于 monthly_flex_credit_purchase_amount
}
```

**2API 实测确认**: `enabledCreditTypes` 字段必须使用**整数数组**：
- 非 Agent 请求: `[1]`
- Agent 请求: `[1, 2]`
- 使用字符串名如 `["CREDIT_TYPE_PROMPT"]` 会被 API 拒绝

来自 `google/internal/cloud/code/v1internal/credits.pb.go`。推导依据：`prompt_credits_used`, `flow_credits_used`, `monthly_flex_credit_purchase_amount`。

---

## 6. Proto 文件引用

| Proto 路径 | 包 |
|------------|---|
| `third_party/jetski/codeium_common_pb/codeium_common.proto` | exa.codeium_common_pb |
| `third_party/jetski/language_server_pb/language_server.proto` | exa.language_server_pb |
| `third_party/jetski/api_server_pb/api_server.proto` | exa.api_server_pb |
| `third_party/jetski/product_analytics_pb/product_analytics.proto` | exa.product_analytics_pb |
| `third_party/jetski/seat_management_pb/seat_management.proto` | exa.seat_management_pb |
| `third_party/jetski/cascade_plugins_pb/cascade_plugins.proto` | exa.cascade_plugins_pb |
| `third_party/jetski/browser_pb/browser.proto` | exa.browser_pb |
| `third_party/jetski/extension_server_pb/extension_server.proto` | exa.extension_server_pb |
| `google/internal/cloud/code/v1internal/prediction_service.proto` | google.internal.cloud.code.v1internal |
| `google/internal/cloud/code/v1internal/v1internal.proto` | google.internal.cloud.code.v1internal |
| `google/internal/cloud/code/v1internal/jetski_service.proto` | google.internal.cloud.code.v1internal |
| `google/cloud/aiplatform/master/prediction_service.proto` | google.cloud.aiplatform.master |
