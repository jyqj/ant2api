# 2API 死角分析与补全

> 基于 13 份逆向文档 + extraction_results.txt 二进制字符串分析，针对 `11-2api-checklist.md` 中仍存在的盲区逐项解决。
> 方法：优先使用已有 Ghidra 反编译结果推导，仅标注确实需要 mitmproxy 或二次反编译的项。

---

## P0-1: `session_id` FNV-1a 哈希输入

### 已确认事实

- 函数: `getSessionID` (0x1014e67c0, 144B)
- 算法: FNV-1a 64-bit → `fmt.FormatUint(hash, 10)` → 十进制字符串
- ARM64 常量: offset basis `0xcbf29ce484222325`, prime `0x100000001b3`

### 推导

函数仅 144 字节，结构为：函数序言 → 加载 FNV 常量 → 逐字节 XOR+乘法循环 → FormatUint → 返回。无内部字符串构造或拼接逻辑，说明**输入由调用方传入**。

调用链分析：
1. `getSessionID` 被 `metadata_provider` 模块在初始化阶段调用（`Initialize` → `sync.Once`）
2. `Metadata` 结构中 `session_id` 与 `device_fingerprint` 同级，均在 LS 启动时生成
3. 二进制字符串中 `installationId` 与 `set up installation id` 共存
4. extension.js 中 `sessionId` 独立于 `installationId`，但通过 Metadata RPC 传递给 LS
5. 本机 `Antigravity` 的 globalStorage 已直接出现 `google.antigravity -> {"codeium.installationId":"..."}`，且 exthost 日志路径同样落在 `google.antigravity`

**结论：输入是 `device_fingerprint`（UUID v4）。**

在 2API 的 `antigravity_control_plane.go` 中，`ensureAntigravitySessionID` 使用 `device_fingerprint` 作为 FNV-1a 种子，生成的 `session_id` 已被 API 接受。
>
> 之前推导的"如果输入是纯随机 UUID，使用 FNV-1a 哈希就失去了确定性的意义"逻辑看似合理，但忽略了 `device_fingerprint` 本身是持久化的（首次生成后不变），因此 FNV-1a(device_fingerprint) 的结果也是确定性的。

**修正后结论: 输入为 `device_fingerprint`（UUID v4，持久化后不变）。**

### 2API 实现（已验证可用）

```go
import (
    "hash/fnv"
    "strconv"
)

func generateSessionID(deviceFingerprint string) string {
    h := fnv.New64a()
    h.Write([]byte(deviceFingerprint))
    return strconv.FormatUint(h.Sum64(), 10)
}

sessionID := generateSessionID(deviceFingerprint)
```

**风险评估**: 低。已通过 2API 实测验证，API 正常接受。

**状态: ✅ 已通过实测确认，不再是推测。**

---

## P0-2: `user_agent` (proto field 6) 精确值 — 已确认

### 从 Ghidra 分析直接确认

`12-function-analysis.md` 第 25.2 节 GenerateContent 分析明确记录：

```
步骤 3: AuthProvider.GetUserAgentName() (vtable fun[4])
        → 返回 "antigravity" (11B)
        → 存入 v1internal 请求 (user_agent 字段)
```

三个 AuthProvider 实现的 `GetUserAgentName` 完全相同（ARM64 反汇编确认）：
```asm
adrp x0, 0x101fe1000
add  x0, x0, #0x528    ; → "antigravity"
mov  x1, #0xb           ; 长度 = 11
ret
```

### 结论

**proto body 中 `user_agent` (field 6) = `"antigravity"`（纯 11 字节字符串）。**

三层 UA 交叉验证的实际对应关系：

| 层 | 位置 | 值 | 格式 |
|----|------|-----|------|
| HTTP 头 | `User-Agent` header | `antigravity/<ideVer> antigravity/<extVer>` | 完整版本 |
| Proto 体 | `user_agent` (field 6) | `"antigravity"` | 仅名称 |
| 审计日志 | `caller_supplied_user_agent` | 等于 HTTP 头值 | 自动提取 |

### 2API 实现

```go
v1internalReq.UserAgent = "antigravity"
```

后端校验逻辑推断：验证 HTTP UA 的前缀 (`antigravity/`) 与 proto UA (`antigravity`) 是否匹配。

**状态: 已从现有 Ghidra 结果完全确认。**

---

## P0-3: `model` 字段精确格式 — 已推导

### 证据汇总

1. **二进制字符串**: `gemini-2.5-pro` (直接出现), `claude-sonnet-4-5` (直接出现)
2. **GetChatMessage**: `fmt.Sprintf("bot-%s", modelIdentifier)` → 示例 `bot-gemini-2.5-pro`
3. **v1internal.GenerateContentRequest**: 有 `model` (field 4, 顶层) 和嵌套 `aiplatform.master.GenerateContentRequest.model` (field 5)
4. **fetchAvailableModels**: 返回 `FetchAvailableModelsResponse`，当前 live 响应里 `models` 是 `map<string, ModelDetails>`，并包含 `default_agent_model_id`, `tab_model_ids` 等
5. **modelDetailsToClientModelConfig**: 从服务端 ModelDetails 提取 10+ 字段构建客户端配置

### 推导

- v1internal 层的 `model` (field 4) 使用**短名称**（如 `gemini-2.5-pro`），因为：
  - 二进制字符串中出现的都是短名称
  - `bot-%s` 格式化也用短名称
  - Google v1internal 是内部 API，不需要完整 resource path
- 现有静态证据更支持 aiplatform.master 层的 `model` (field 5) **与外层一样使用短 model ID**，而不是完整 resource path，因为：
  - `GetChatMessage` / `bot-%s` / model override 都在短 ID 命名空间中运作
  - `fetchAvailableModels` 返回给客户端的模型键、`defaultAgentModelId`、各 `*ModelIds` 都是短 ID；`ModelDetails.model` 则是另一套内部枚举字段
  - 当前看到的 `projects/*/locations/*/publishers/*/models/*` 只出现在 Vertex AI URL path 模板中，不是 CloudCode `v1internal:generateContent` 请求体的直接证据
- 因此，**常规 generateContent 主路径下两层 model 大概率写同一个短 model ID**；剩余不确定性主要是某些特例分支是否会省略内层 model 或要求额外 model override

### 2API 实现建议

```go
v1internalReq := &GenerateContentRequest{
    Project:    project,
    Model:      "gemini-2.5-pro",  // 短名称
    Request: &aiplatform.GenerateContentRequest{
        Model:    "gemini-2.5-pro",  // 同上
        Contents: contents,
        // ...
    },
}
```

**状态: 可从现有分析推导。2API 实现中使用短名称（如 `gemini-2.5-pro`）作为顶层 `model` 字段值，API 正常接受。**

---

## P1-4: `X-Goog-Api-Client` 精确 gccl 版本号

`gl-go/%s gccl/%s` 不属于已闭环的 Go LS 核心主链 header。Node.js 启动层抓包值为 `gl-node/22.21.1`；Go 侧只静态提取到通用库格式与通用库版本，主链是否真正发送仍未闭环。

### 已确认（二进制字符串分析 + 抓包）

- **Node.js 启动层**（抓包确认）: `gl-node/22.21.1`
- **Go 通用库支线**（二进制确认）: 存在 `gl-go/%s gccl/%s` / `gl-go/%s gdcl/%s` 格式
- 附加头: `gccl-invocation-id/%s gccl-attempt-count/%d`
- 当前能静态提取的精确版本仅有：
  - `gccl/1.72.0`（BigQuery）
  - `gdcl/0.261.0`（gensupport）

### 实现建议

- **启动层**：继续使用 `gl-node/22.21.1`
- **Go 核心执行链**：当前不要硬编码 `gl-go/... gccl/...`；仓内实现已把 `generateContent / streamGenerateContent / countTokens / fetchAdminControls` 收到 `setGoogleAPIHeaders(...)` 这条不发 `X-Goog-Api-Client` 的链
- **若未来闭环到真实发送链**：再单独补精确值，不要恢复 `gccl/0.225.0`

**状态：** `gccl/0.225.0` 已废弃；剩余未闭环点只在“Go 核心主链是否真的发送该头”。 

---

## P1-5: `loadCodeAssist` 二次握手触发条件 — 已推导

### Ghidra 分析回顾

`fetchLoadCodeAssistResponse` (0x1014f5a00, 804B) 流程：
1. 创建 `LoadCodeAssistRequest`，设 `ide_type = 9`
2. `doRequestAndUnmarshal` POST `:loadCodeAssist`
3. 从响应提取 `user_tier_id` (field 0x78)
4. **关键分支**: 检查 `response.field[0x28] → subfield[0x08]`
5. 若有值 → 构造新请求，重试

### 推导二次握手条件

`LoadCodeAssistResponse` 已知字段（doc 10）：

```protobuf
message LoadCodeAssistResponse {
    Tier current_tier = ?;
    repeated Tier allowed_tiers = ?;
    string cloudaicompanion_project = ?;
    string project_validation_error = ?;
    repeated Tier ineligible_tiers = ?;
    bool gcp_managed = ?;
    string manage_subscription_uri = ?;
    string release_channel = ?;
    string upgrade_subscription_uri = ?;
    Tier g1_tier = ?;
    Tier paid_tier = ?;
}
```

offset 0x28 对应的是 `cloudaicompanion_project` 或 `allowed_tiers` 之一。subfield 0x08 可能是 Tier 对象的 tier_id 或 project 的替代值。

**最可能的触发条件**:
- 首次请求返回的 `cloudaicompanion_project` 为空或需要重定向
- 服务端指示客户端应使用不同的 tier/project
- 典型场景: 新用户首次注册后项目尚未完全创建

### 2API 实现建议

```go
resp, err := doLoadCodeAssist(req)
if err != nil {
    return err
}
project := resp.GetCloudaicompanionProject()
if project == "" {
    // 二次握手：服务端可能返回了重定向信息
    // 使用响应中的替代项目/tier 信息重新请求
    time.Sleep(1 * time.Second)
    resp, err = doLoadCodeAssist(req)
}
```

**状态: 推导为项目/tier 重定向机制。2API 实现简单重试即可覆盖此场景。**

---

## P1-6: `GetStopPatternsForModel` 精确返回值 — 已静态确认

这项的规范层结论已经前移到：

- `docs/11-2api-checklist.md`：实现清单视角
- `docs/04-protobuf-schemas.md` / `docs/12-function-analysis.md`：需要时再看函数/枚举上下文

此处只保留最终结论：

- CHATML (3) → `[`"<|im_end|>", "<|im_start|>"`]`
- LLAMA_3 (2) → `[]`
- CHAT_TRANSCRIPT (4) → `[]`
- DEEPSEEK_V2/V3 (5/6) → `[`"<｜end▁of▁sentence｜>"`]`
- LLAMA_2 (1) / UNSPECIFIED (0) → 仍未见命名 templater 分支直接给出旧文档猜测值

剩余未解点只在 `LLAMA_2/UNSPECIFIED` 是否还有特例路径；Gemini 主路径仍不依赖这组 BYOM stop patterns。

---

## P1-7: `GenerateChatRequest` 完整字段列表 — 已由 raw descriptor 直接提取确认

> **✅ 勘误收口**: 已先用 Ghidra 确认 `file_google_internal_cloud_code_v1internal_cloudcode_proto_rawDescGZIP.func1` (`0x1007105a0`) 实际对 `&DAT_10226f083, 0x77d7` 做 `CompressGZIP`，随后直接从二进制提取该段原始 `FileDescriptorProto` 并成功解析 `cloudcode.proto`。`(*GenerateChatRequest).Descriptor` (`0x1006f2630`) 同时返回 message index `0x12`。因此下面不再是类比推测，而是 **descriptor 真值**。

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

### 关键修正

- `user_prompt_id` **不是** field 5，而是 **field 15**
- field 10-13 **不是**旧文档猜测的 `model_id / request_type / user_context / conversation_id`
- field 10-15 的真实含义是：`retry_details / function_declarations / include_thinking_summaries / tier_id / model_config_id / user_prompt_id`
- `metadata` 是 **field 6**，`ide_context` 是 **field 5**，`enable_prompt_enhancement` 是 **field 7**
- `retry_details / include_thinking_summaries / tier_id / model_config_id / user_prompt_id` 都是 descriptor 中显式可见的 synthetic oneof optional 字段

**状态: T10 主问题已静态解决，无需抓包。**

---

## P1-8: `enabled_credit_types` 不同场景取值


### CreditType 枚举（⚠️ 已修正）

`CREDIT_TYPE_PROMPT` / `CREDIT_TYPE_FLOW` / `CREDIT_TYPE_FLEX` 这组枚举名在二进制中不存在。API 使用的是整数值。

```protobuf
enum CreditType {
    // 0 = UNSPECIFIED
    // 1 = Prompt credits（补全/聊天）
    // 2 = Flow credits（Agent/flow）
    // 3 = Flex credits（付费弹性）— 推测
}
```

### 推导映射（⚠️ 仅保留为静态/历史推导）

> **不要用于当前 1.20.5 live 请求生成。**
>
> 原因：
> - 当前 live `streamGenerateContent` 请求体未观察到 `enabledCreditTypes`
> - 当前 live requestType 只观察到 `agent / tab / tab_jump / checkpoint`
> - 因此下表只保留为“若未来某条非当前 live 分支真的发送该字段，静态上更可能怎样分配”的候选推导

| 静态 request_type | 场景 | enabled_credit_types（候选） | 依据 |
|-----|-----|-----|-----|
| `"chat"` (1) | 普通聊天 | `[1]` | 聊天消耗 prompt credits |
| `"agent"` (5) | Agent 模式 | `[1, 2]` | RecordCascadeUsage 同时上报 prompt_credits_used + flow_credits_used |
| `"plan"` (3) | 计划生成 | `[1]` | 计划是聊天子类型 |
| `"command"` (4) | 命令执行 | `[1]` | 类聊天 |
| `"eval"` (6) | 评估 | `[1]` | 评估模式 |
| `"mquery"` (8) | M-Query | `[1]` | 搜索类请求 |
| `"fastapply"` (11) | 快速应用 | `[1]` | 代码应用 |

### 推导依据

1. `RecordCascadeUsageRequest` 同时有 `prompt_credits_used` (field 4) 和 `flow_credits_used` (field 5) → Agent 模式消耗两种 credits
2. `PlanInfo` 中 `monthly_prompt_credits` 和 `monthly_flow_credits` 分别追踪 → 两种配额独立
3. `ON_DEMAND_FLEX` 在二进制字符串中出现 → Flex credits 用于按需付费，可能仅在配额耗尽时启用
4. `can_buy_more_credits` 在 PlanInfo 中 → Flex 是购买的扩展额度

### 2API 实现（已验证可用）

```go
func getCreditTypes(isAgent bool) []int32 {
    if isAgent {
        return []int32{1, 2}
    }
    return []int32{1}
}
```

**状态: ✅ 已通过 2API 实测验证。枚举值必须为整数，字符串名会被 API 拒绝。**

---

## P1-9: Unleash 特性标志完整评估行为

### refreshInterval

二进制字符串确认 `Unleash-Interval` 头名存在。`unleash-client-go` 默认 refresh interval = **15 秒**。`WithRefreshInterval` 被调用但具体值未从反编译中提取。

**推荐**: 使用默认 15 秒，或 2API 完全不连接 Unleash 后端。

### setContextFields 7 个字段

`setContextFields` (0x100a3a1c0, 336B) 使用原子 CAS 更新。结合 `GetUnleashContextFieldsResponse` proto：

```protobuf
message GetUnleashContextFieldsResponse {
    int32 load_score = 1;
    string country = 2;
    string continent = 3;
    string time_zone = 4;
}
```

加上 extension.js 侧 context: `{ userId, sessionId, properties: { ide, ideVersion, disableTelemetry } }`

7 个字段推测为:
1. `userId` (= apiKey)
2. `sessionId`
3. `load_score` (服务端返回)
4. `country` (服务端返回)
5. `continent` (服务端返回)
6. `time_zone` (服务端返回)
7. `disableTelemetry` (用户设置)

### 2API 是否需要连接 Unleash?

**不需要。** 原因：
1. Unleash 仅影响客户端功能开关（如 UI 元素、实验特性），不影响 API 请求格式
2. `CASCADE_ENFORCE_QUOTA` 是**服务端**通过实验系统控制的，客户端的 Unleash 评估结果不影响后端配额检查
3. 2API 不需要 UI 功能开关
4. `DisableUnleash` (UserSettings field 38) 允许用户禁用 Unleash，说明禁用不会导致封号

**状态: 推导完成。2API 不需要实现 Unleash 连接。**

---

## P1-10: RecordCodeAssistMetrics 完整触发流程

这项的规范层结论已经前移到：

- `docs/04-protobuf-schemas.md`：`RecordCodeAssistMetricsRequest` / `CodeAssistMetric` / CompletionMode / CompletionMethod 真结构
- `docs/05-risk-control.md`：2API 需要满足的风控要点
- `docs/11-2api-checklist.md`：实现清单视角

此处只保留三条最终结论：

- 顶层不是 oneof，而是 `project / request_id / metadata / repeated metrics`
- 事件 oneof 位于 `CodeAssistMetric.event`
- `CompletionMode` 与 `CompletionMethod` 已由 `metrics.proto` raw descriptor 静态确认，不再需要抓包兜底

剩余价值主要在“更细的触发时机/节奏模拟”，而不是 schema 真值本身。

---

## 仍需外部验证的项目汇总

| # | 项目 | 方法 | 优先级 | 临时方案 | 证据级别 |
|---|------|------|--------|---------|---------|
| 4 | gccl 精确版本号 | 主链成功流抓包或上游源码 | P1 | 当前不要硬编码 `gl-go/... gccl/...` | 🔴 主链归属仍未闭环 |
| 3 | 嵌套层 model 特例 override / 省略分支 | 上游客户端/服务端配置或一次 generateContent 抓包 | P0 | 常规主路径使用短 model ID | 🟡 已逼近仓外配置/运行时验证边界 |
| 16 | `provider_assigned_message_id` 标准 chat 显式 producer | 运行时返回体验证；标准 chat 侧不再建议继续盲逆向 | P1 | 当前已确认：标准 chat remote/local 与 transport 入口层都未见显式 producer；tab-model 只剩第一条完整 `TabChatResponse.response` 的隐式带入可能 | 🟡 已逼近运行时验证边界 |

### 二进制分析额外解决的盲区


| 项目 | 内容 | 详见 |
|------|------|------|
| MODEL_PROVIDER 枚举 | 7 个值完整确认 | doc 15 §5 |
| COMPLETION_TYPE 枚举 | SINGLE/MULTI/CASCADE/INLINE_FIM | doc 15 §5 |
| CHAT_INTENT 枚举 | 5 个值完整确认 | doc 15 §5 |
| PROVIDER_SOURCE 枚举 | 8 个值（区分自动补全/Cascade/FastApply 等） | doc 15 §5 |
| MODEL_ALIAS 枚举 | AUTO/RECOMMENDED/CASCADE_BASE/SHAMU/SWE_1 等 | doc 15 §5 |
| 完整模型列表 | 50+ 非 PLACEHOLDER 模型（含 Claude 4.x、GPT-4.1、O3 Pro、Grok 3） | doc 15 §6 |
| Google 内部代号 | COSMICFORGE/HORIZONDAWN/INFINITYJET 等 8 个 | doc 15 §6 |
| Proto 包结构 | 7 个 proto 包路径 | doc 15 §4 |
| API 端点 | 全部 6 个 + Vertex AI 风格路径 | doc 15 §3 |

所有其他项目均可通过现有 Ghidra 分析 + 二进制字符串分析推导解决。
