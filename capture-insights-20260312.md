# 抓包洞察 2026-03-12

> 来源:
> - `tools/captures/capture_20260312_105745.json` — 20 flows（Fast 模式 "你好"）
> - `tools/captures/capture_20260312_112453.json` — 128 flows（Planning 模式多轮 + Tab 补全）
> 客户端版本: **1.20.5**（docs 默认 1.19.6）
> 历史对比: `capture_20260306_214253.json`（87 flows，纯启动 + Unleash）

---

## 零、UI 模式与协议层映射（关键修正）

### Antigravity 只有两种聊天模式

| UI 名称 | 说明 | 协议层 requestType |
|---------|------|-------------------|
| **Fast** | Agent will execute tasks directly | `agent` |
| **Planning** | Agent can plan before executing tasks | `agent` |

**不存在 "Ask" 模式**。docs 中提到的 `requestType=chat` 和 `requestType=plan` 在真实客户端中**从未出现**。两种 UI 模式在协议层都是 `requestType=agent`。

### Fast vs Planning 的协议层差异

| 维度 | Fast | Planning |
|------|------|---------|
| `requestType` | `agent` | `agent` |
| `toolConfig` | `{"functionCallingConfig":{"mode":"VALIDATED"}}` | 相同 |
| 可用 tools | 20 个核心工具 | 核心工具 + MCP 工具（本例 ~90 个） |
| 单次对话 agent steps | 少（本例 1 步） | 多（本例 8 步，step 4→38） |
| checkpoint 数 | 1 | 4 |
| trajectory 行为 | 单次请求 | 同一 trajectory 内多步迭代 |

### 实际捕获到的全部 requestType

```
agent, tab, tab_jump, checkpoint
```

docs 中列出但从未出现的: `chat`, `plan`, `command`, `context_check`, `eval`, `mquery`, `generate_commit_message`, `fastapply`。这些可能存在于旧版本或特定触发条件下，但当前 1.20.5 的标准操作中不会产生。

### 所有 metrics 统一使用 conversationOffered

128 flows 中共 57 条 `recordCodeAssistMetrics`，**全部**使用 `conversationOffered` 事件，按 `initiationMethod` 区分来源：

| initiationMethod | 含义 | 特有字段 | 数量 |
|-----------------|------|---------|------|
| `TAB` | Tab 自动补全 | 无 | 45 |
| `AGENT` | Agent 聊天（Fast/Planning） | `isAgentic=true`, `trajectoryId`, `includedCode` | 8 |
| *(无)* | Checkpoint 自动请求 | 无额外字段 | 4 |

**`inlineCompletionOffered` 和 `inlineCompletionAccepted` 在全部抓包中从未出现。** docs 中关于 inline completion 事件的描述可能是旧版本行为或未被当前 1.20.5 使用的路径。

---

## 一、docs 需修正的硬错

### 1. StreamGenerateContent 请求体只有 6 个顶层字段

**实际抓包**:
```json
{
  "model": "claude-opus-4-6-thinking",
  "project": "khaki-federation-50tgx",
  "requestId": "agent/1773285222788/76836d6a-cc5b-4238-9c33-3f393371bbc6/4",
  "requestType": "agent",
  "userAgent": "antigravity",
  "request": { "contents": [...], "generationConfig": {...}, "sessionId": "...", "systemInstruction": {...}, "toolConfig": {...}, "tools": [...] }
}
```

**docs 声称存在但实际不存在的字段**:

| 字段 | docs 出处 | 抓包结论 |
|------|----------|---------|
| `conversationId` | docs/11:100, docs/10:220-228 | ❌ 不在请求体中 |
| `enabledCreditTypes` | docs/11:123 | ❌ 不在请求体中 |
| `userPromptId` | docs/11:126 | ❌ 不在请求体中 |
| `userDefinedCloudaicompanionProject` | docs/11:116 | ❌ 不在请求体中 |
| `cacheRequestOptions` | docs/11:78 | ❌ 不在请求体中 |

> **影响**: 上一轮代码修改中注入 `conversationId` 和 `userDefinedCloudaicompanionProject` 的逻辑需要回退或确认是否会被后端忽略。`addPromptCacheFields()` 空实现反而是正确的——Prompt Cache 元数据走的是 `recordTrajectoryAnalytics`，不是请求体。

### 2. 核心层 Headers 极简，没有 trace-id / goog-user-project

**实际核心层 headers**（StreamGenerateContent）:
```
User-Agent: antigravity/1.20.5 darwin/arm64
Content-Type: application/json
Authorization: Bearer ya29...
Accept-Encoding: gzip
```

**docs 声称必需但实际不存在的 headers**:

| Header | docs 出处 | 抓包结论 |
|--------|----------|---------|
| `x-cloudaicompanion-trace-id` | docs/11:40 "每个请求生成唯一 trace ID" | ❌ 核心层不发送 |
| `X-Goog-User-Project` | docs/11:39 | ❌ 核心层不发送 |
| `x-goog-request-params` | docs/11:199 参考代码 | ❌ 核心层不发送 |
| `X-Goog-Api-Client` | docs/11:38 已明确核心层不硬编码 | ✅ 确认不发送（docs 这点对了） |

> **结论**: 核心层（Go LS → Google API）的 headers 比 docs 描述的简单得多。只有 `User-Agent` + `Content-Type` + `Authorization` + `Accept-Encoding`。启动层（Node.js）才有完整的 `X-Goog-Api-Client` / `Client-Metadata` 等。

### 3. request_id 首段是 requestType，不是 model name

**实际抓包**:
- Agent 请求: `agent/1773285222788/76836d6a-cc5b-4238-9c33-3f393371bbc6/4`
- Checkpoint 请求: `checkpoint/c28930e6-eb03-4d45-86bb-336cf4ccc909`

**docs/11:46 原文**: "首段当前收敛到 `chat_model_name -> model_name` fallback 再做可选归一化"

**实际规则**:
- 首段 = **requestType** 的小写字符串（`agent`, `checkpoint` 等）
- 四段格式: `<requestType>/<epoch_ms>/<trajectory_id>/<step_index>`
- 两段格式: `<requestType>/<uuid>`

> **影响**: 上一轮的 `resolveRequestIDModelName()` 函数逻辑（优先取 chatModelName）是错的。首段应该直接用 requestType。

### 4. fetchAdminControls 是 POST，不是 GET

**实际抓包**:
```
POST /v1internal:fetchAdminControls
Body: {"project":"khaki-federation-50tgx"}
```

**docs/11:48 原文**: "应实现成 GET `/v1internal:fetchAdminControls?project=...`"

> **注意**: docs/11:61 又说 "运行时验证" 已覆盖 GET 形式。但抓包显示真实客户端发 POST。需要确认是否版本间有变化（1.19.6 → 1.20.5）。

### 5. LoadCodeAssist 响应无 planInfo / userStatus

**实际响应 top-level keys**:
```
allowedTiers, cloudaicompanionProject, currentTier, gcpManaged, paidTier, upgradeSubscriptionUri
```

**docs/10:37-121 声称**: `GetUserStatus` 聚合多个后端状态，`PlanInfo` 含 `max_num_premium_chat_messages` 等

**实际**: `planInfo` 和 `userStatus` 都不在 `loadCodeAssist` 或 `fetchUserInfo` 响应中。`fetchUserInfo` 只返回 `{"userSettings":{"telemetryEnabled":true},"regionCode":"US"}`；并且 2026-03-12 当前 live 样本里的 `fetchUserInfo` 请求体是 **`{}`**，不是 `{"project":"..."}`。

> **影响**: 上一轮修改的 "从 loadCodeAssist/fetchUserInfo 提取 server-side planInfo" 逻辑永远不会命中。本地构造可能确实是唯一的做法。

---

## 二、新发现的端点和行为

### 1. recordTrajectoryAnalytics — 全新端点

`POST /v1internal:recordTrajectoryAnalytics`，body 约 170KB，包含极其丰富的执行轨迹数据。

**关键结构**:
```json
{
  "trajectory": {
    "cascadeId": "uuid",
    "trajectoryId": "uuid",
    "trajectoryType": "CORTEX_TRAJECTORY_TYPE_CASCADE",
    "source": "CORTEX_TRAJECTORY_SOURCE_CASCADE_CLIENT",
    "executorMetadatas": [{
      "executionId": "uuid",
      "lastStepIdx": 5,
      "numGeneratorInvocations": 1,
      "terminationReason": "EXECUTOR_TERMINATION_REASON_NO_TOOL_CALL"
    }],
    "generatorMetadata": [{
      "chatModel": {
        "chatStartMetadata": {
          "cacheBreakpoints": [{
            "contentChecksum": "08e393cf",
            "index": 2,
            "options": { "type": "CACHE_CONTROL_TYPE_EPHEMERAL" }
          }],
          "systemPromptCache": {
            "contentChecksum": "7d173618",
            "options": { "type": "CACHE_CONTROL_TYPE_EPHEMERAL" }
          },
          "contextWindowMetadata": {
            "estimatedTokensUsed": 4739,
            "tokenBreakdown": {
              "groups": [
                { "name": "0: USER_INPUT", "numTokens": 107 },
                { "name": "1: CONVERSATION_HISTORY", "numTokens": 1546 },
                { "name": "2: KNOWLEDGE_ARTIFACTS", "numTokens": 2504 },
                { "name": "3: EPHEMERAL_MESSAGE", "numTokens": 582 }
              ]
            }
          },
          "latestStableMessageIndex": 2,
          "timeSinceLastInvocation": "0s"
        },
        "completionConfig": { "temperature": 0.4, "topK": "50", ... },
        "model": "...",
        "responseModel": "...",
        "usage": { ... },
        "tools": [...],
        "streamingDuration": "...",
        "timeToFirstToken": "..."
      }
    }],
    "steps": [{ "metadata": {...}, ... }],
    "metadata": {
      "createdAt": "...",
      "workspaceUris": ["file:///Users/jin/Desktop/antigravity2api"],
      "workspaces": [{ "repository": {...} }]
    }
  }
}
```

> **重要**: Prompt Cache 的 `cacheBreakpoints` 和 `systemPromptCache` 是在这个端点上报的，不是写在 `streamGenerateContent` 请求体中。docs 中关于 `cacheRequestOptions` 应注入请求体的说法与实际不符。

### 2. checkpoint 请求类型

Agent 聊天会触发两个 `streamGenerateContent`：
1. **主请求**: `requestType=agent`, model=用户选择的模型（如 claude-opus-4-6-thinking）
2. **后续请求**: `requestType=checkpoint`, model=`gemini-2.5-flash-lite`（自动生成摘要/检查点）

Checkpoint 的 `request` 内部没有 `toolConfig`，但有 `tools` 里的 `do_not_call` 占位声明。

### 3. RecordCodeAssistMetrics 的 conversationOffered 事件

聊天请求上报使用 `conversationOffered`（不是 `inlineCompletionOffered`）:

```json
{
  "project": "khaki-federation-50tgx",
  "requestId": "uuid",
  "metadata": { "ideType": "ANTIGRAVITY", "ideVersion": "1.20.5", "platform": "DARWIN_ARM64" },
  "metrics": [{
    "timestamp": "2026-03-12T03:13:46.853947Z",
    "conversationOffered": {
      "status": "ACTION_STATUS_NO_ERROR",
      "traceId": "8844774ad75abed3",
      "streamingLatency": {
        "firstMessageLatency": "4.059110916s",
        "totalLatency": "4.066950s"
      },
      "isAgentic": true,
      "initiationMethod": "AGENT",
      "trajectoryId": "76836d6a-cc5b-4238-9c33-3f393371bbc6"
    }
  }]
}
```

注意事项:
- `requestId` 是独立 UUID，不是 streamGenerateContent 的 requestId
- `traceId` 与 streamGenerateContent 响应中的 `traceId` 一致
- Agent 请求会有 `isAgentic: true` + `initiationMethod: "AGENT"` + `trajectoryId`
- Checkpoint 请求没有 `isAgentic`/`initiationMethod`/`trajectoryId`

### 4. SSE 响应中的 cachedContentTokenCount

StreamGenerateContent 响应的 `usageMetadata` 中包含 `cachedContentTokenCount`:
```json
{
  "promptTokenCount": 24343,
  "candidatesTokenCount": 58,
  "totalTokenCount": 24401,
  "cachedContentTokenCount": 19408
}
```

这说明 Prompt Cache 在**服务端**是生效的，即使请求体中没有显式的 `cacheRequestOptions`。cache 行为可能由服务端根据历史请求自动管理。

### 5. cascadeNuxes 端点

`GET /v1internal/cascadeNuxes`（启动层，带 Node.js UA）返回推广/通知消息:
```json
{
  "cascadeNuxes": [
    {
      "uid": 22,
      "location": "CASCADE_NUX_LOCATION_MODEL_SELECTOR",
      "analyticsEvent": "AGENT_NUX_EVENT_GEMINI_3_1_PRO_CHAT_CLIENT",
      "title": "Introducing Gemini 3.1 Pro!",
      "body": "Available in the latest version of Antigravity."
    }
  ]
}
```

---

## 三、两个独立的 Unleash 实例（已确认）

| 实例 | SDK | API Key 后缀 | 端点 | 刷新间隔 |
|------|-----|-------------|------|---------|
| Go LS | `unleash-client-go:4.5.0` | `...e0c67712d1` | `/api/client/register` + `/api/client/features` | 60s |
| Extension | `unleash-client-js:3.7.8` | `...2625ba4516` | `/api/frontend` + `/api/frontend/client/metrics` | ~15s |

Go LS 的 register body 暴露了构建信息:
```
platformVersion: go1.27-20260209-RC00 cl/867831283 +86f7959aa6 X:fieldtrack,boringcrypto,simd
```

Extension 的 context 使用 OAuth access token 作为 `userId`。

---

## 四、上一轮代码修改的影响评估

| 修改 | 方向是否正确 | 评估 |
|------|------------|------|
| `resolveRequestIDModelName()` 优先取 chatModelName | ❌ 应取 requestType | 需回退，首段应直接用 requestType |
| `addConversationID()` 注入 conversationId | ⚠️ 待确认 | 抓包中没有此字段，可能被后端忽略但也可能触发异常 |
| `userDefinedCloudaicompanionProject: false` | ⚠️ 待确认 | 抓包中没有此字段 |
| UserStatus/PlanInfo 从 server 提取 | ⚠️ 不会命中 | server 响应不含这些字段，但代码有 fallback 不会报错 |
| fetchAvailableModels 响应元数据解析 | ✅ 正确 | 响应确实含 defaultAgentModelId / commandModelIds 等 |
| Unleash context fallback 收紧 | ✅ 方向正确 | 但仍需抓 getUnleashContextFields 验证 |
| RecordCodeAssistMetrics accepted 增加字段 | ⚠️ 仅对 inline | 需抓 tab 补全验证 InlineCompletionAccepted 的真实 schema |

---

## 五、抓包覆盖进度

### 已覆盖

| # | 项目 | 结论 |
|---|------|------|
| 1 | Tab 补全 metrics | ✅ 使用 `conversationOffered(initiationMethod=TAB)`，**不是** `inlineCompletionOffered` |
| 2 | 标准 chat 模式 | ✅ 不存在 Ask 模式；Fast/Planning 都是 `requestType=agent` |
| 3 | 多轮对话 | ✅ 同一 trajectory 内多步迭代，`conversationId` 确认不存在于请求体 |
| 4 | Plan 模式 | ✅ 与 Fast 模式相同 requestType，差异仅在 tools 和迭代次数 |
| 5 | Tab 补全请求格式 | ✅ `requestType=tab`/`tab_jump`，model=`tab_flash_lite_preview`/`tab_jump_flash_lite_preview` |
| 6 | recordTrajectoryAnalytics | ✅ 新端点已完整捕获，含 Prompt Cache 元数据 |
| 7 | Unleash Go LS metrics | ✅ 60s 间隔上报 toggle 使用统计 |
| 8 | 极简控制面请求面 | ✅ `loadCodeAssist / fetchAvailableModels / fetchUserInfo / fetchAdminControls` 在 2026-03-12 live 中都抓到了仅含 `Authorization / User-Agent / Content-Type / Accept-Encoding` 的极简 `antigravity/...` surface |

### 仍未覆盖

| # | 缺失项 | 说明 |
|---|--------|------|
| 1 | `countTokens` 请求 | 128 flows 中未出现，可能仅在特定条件触发 |
| 2 | `recordClientEvent` | 未出现，可能走 Extension 层（非 Go LS），或由 Electron 前端直接调 |
| 3 | `getUnleashContextFields` | 未出现，可能是 Go LS 内部 RPC 不经过 HTTP |
| 4 | `onboardUser` | 仅首次使用触发 |
| 5 | `requestType=chat/plan/command/mquery/...` | 可能需要特定 UI 操作或旧版本 |
| 6 | `inlineCompletionOffered/Accepted` | 可能已废弃，或仅旧版本使用 |

---

## 六、FetchAvailableModels 完整响应结构（1.20.5 版本）

响应的 `models` 是一个 **map**（key=modelId, value=ModelDetails），不是 array:

```json
{
  "models": {
    "claude-opus-4-6-thinking": {
      "displayName": "Claude Opus 4.6 (Thinking)",
      "supportsImages": true,
      "supportsThinking": true,
      "thinkingBudget": 1024,
      "maxTokens": 200000,
      "maxOutputTokens": 64000,
      "tokenizerType": "LLAMA_WITH_SPECIAL",
      "quotaInfo": { "remainingFraction": 1 },
      "model": "MODEL_PLACEHOLDER_M26",
      "apiProvider": "API_PROVIDER_ANTHROPIC_VERTEX",
      "modelProvider": "MODEL_PROVIDER_ANTHROPIC"
    },
    "tab_jump_flash_lite_preview": {
      "maxTokens": 16384,
      "maxOutputTokens": 4096,
      "tokenizerType": "LLAMA_WITH_SPECIAL",
      "quotaInfo": { "remainingFraction": 1 },
      "model": "MODEL_PLACEHOLDER_M28",
      "apiProvider": "API_PROVIDER_GOOGLE_GEMINI",
      "modelProvider": "MODEL_PROVIDER_GOOGLE",
      "supportsCumulativeContext": true,
      "tabJumpPrintLineRange": true,
      "supportsEstimateTokenCounter": true,
      "addCursorToFindReplaceTarget": true,
      "toolFormatterType": "TOOL_FORMATTER_TYPE_XML"
    }
  },
  "defaultAgentModelId": "gemini-3.1-pro-high",
  "agentModelSorts": [{ "displayName": "Recommended", "groups": [...] }],
  "commandModelIds": ["gemini-3-flash"],
  "tabModelIds": ["chat_20706", "chat_23310", "tab_flash_lite_preview", "tab_jump_flash_lite_preview"],
  "imageGenerationModelIds": ["gemini-3.1-flash-image"],
  "mqueryModelIds": ["gemini-2.5-flash-lite"],
  "webSearchModelIds": ["gemini-2.5-flash"],
  "commitMessageModelIds": ["gemini-2.5-flash"],
  "deprecatedModelIds": {
    "claude-opus-4-5-thinking": { "newModelId": "claude-opus-4-6-thinking", "oldModelEnum": "MODEL_PLACEHOLDER_M12", "newModelEnum": "MODEL_PLACEHOLDER_M26" }
  }
}
```

新发现的 ModelDetails 字段（docs 未记录）:
- `supportsCumulativeContext`: boolean
- `tabJumpPrintLineRange`: boolean
- `supportsEstimateTokenCounter`: boolean
- `addCursorToFindReplaceTarget`: boolean
- `toolFormatterType`: string enum
- `requiresLeadInGeneration`: boolean
- `recommended`: boolean
- `minThinkingBudget`: int

全部 17 个模型 ID:
`chat_20706, chat_23310, claude-opus-4-6-thinking, claude-sonnet-4-6, gemini-2.5-flash, gemini-2.5-flash-lite, gemini-2.5-flash-thinking, gemini-2.5-pro, gemini-3-flash, gemini-3-pro-high, gemini-3-pro-low, gemini-3.1-flash-image, gemini-3.1-pro-high, gemini-3.1-pro-low, gpt-oss-120b-medium, tab_flash_lite_preview, tab_jump_flash_lite_preview`

---

## 七、deprecatedModelIds 结构变化

docs 中 `deprecated_model_ids` 是 `repeated string`，但实际响应是一个 **map**:

```json
"deprecatedModelIds": {
  "claude-opus-4-5-thinking": {
    "newModelId": "claude-opus-4-6-thinking",
    "oldModelEnum": "MODEL_PLACEHOLDER_M12",
    "newModelEnum": "MODEL_PLACEHOLDER_M26"
  }
}
```

包含迁移元数据（旧 → 新的 enum 映射），不只是一个 ID 列表。

---

## 八、Prompt Cache 机制（关键修正）

### 核心结论：缓存完全由服务端管理，客户端不发送任何缓存控制字段

**请求体中无任何 cache 相关字段**：
- `cacheRequestOptions`: ❌ 不存在
- `cacheBreakpoints`: ❌ 不存在
- `promptCacheOptions`: ❌ 不存在
- 无 cache 相关 HTTP headers

**cache hit 和 cache miss 的请求在结构上完全相同**，唯一差异是 contents 长度（因为对话在增长）。

### 缓存命中由服务端自动判定

以 claude-opus-4-6-thinking (API_PROVIDER_ANTHROPIC_VERTEX) 为例：

| 请求 | Step | 缓存读取 | 新输入 | 总量 | 消息数 | 间隔 | 状态 |
|------|------|---------|-------|------|-------|------|------|
| #21 | 4 | 0 | 40,372 | 40,372 | 9 | 0s | MISS（首次请求） |
| #26 | 8 | 0 | 45,328 | 45,328 | 12 | 8.0s | MISS（systemInstruction 变化） |
| #29 | 11 | 44,908 | 686 | 45,594 | 14 | 15.6s | HIT 98% |
| #35 | 15 | 45,174 | 3,531 | 48,705 | 15 | 3.8s | HIT 93% |
| #101 | 21 | 0 | 56,705 | 56,705 | 17 | 4.0s | MISS（新对话上下文?） |
| #114 | 24 | 45,977 | 11,936 | 57,913 | 20 | 41.5s | HIT 79% |
| #116 | 32 | 57,431 | 13,769 | 71,200 | 21 | 9.6s | HIT 81% |
| #118 | 38 | 69,764 | 24,588 | 94,352 | 23 | 7.9s | HIT 74% |

**规律**：
1. 首次请求一定 MISS（无缓存可用）
2. `systemInstruction` 变化时 MISS（系统提示从 8KB 变到 36KB 后触发）
3. 后续请求自动 HIT：服务端识别相同前缀（system prompt + 已有对话历史），只对增量部分计费
4. `cacheReadTokens` 随对话增长而增长（更多历史被缓存）
5. cache 按模型隔离：`checkpoint (gemini-2.5-flash-lite)` 从不命中缓存

### Tab 补全的缓存

Tab 模型 (`tab_flash_lite_preview`) 也有服务端缓存：
- 每次稳定缓存 ~2,044 tokens（= system instruction 部分）
- 总 prompt 4,500-5,900 tokens，缓存率 39-45%
- 偶尔 MISS（可能是系统提示内容变化或缓存过期）

### Checkpoint 不命中缓存

`checkpoint` 请求 (`gemini-2.5-flash-lite`) 的 `cachedContentTokenCount` 始终为 0。可能原因：
- 不同的内部模型实例，缓存不共享
- 或服务端对 checkpoint 类型不启用缓存

### recordTrajectoryAnalytics 中的缓存元数据（事后报告）

缓存信息在 `recordTrajectoryAnalytics` 的 `chatStartMetadata` 中**事后上报**：

```json
{
  "chatStartMetadata": {
    "cacheBreakpoints": [
      {
        "contentChecksum": "47300701",
        "index": 4,
        "options": { "type": "CACHE_CONTROL_TYPE_EPHEMERAL" }
      },
      {
        "contentChecksum": "8f4ad5dc",
        "index": 2,
        "options": { "type": "CACHE_CONTROL_TYPE_EPHEMERAL" }
      }
    ],
    "systemPromptCache": {
      "contentChecksum": "bdc20297",
      "options": { "type": "CACHE_CONTROL_TYPE_EPHEMERAL" }
    },
    "latestStableMessageIndex": 4,
    "timeSinceLastInvocation": "8.020747s"
  },
  "lastCacheIndex": 4
}
```

**字段含义**：
- `cacheBreakpoints`: 标记哪些 content 消息索引位置可作为缓存断点，每个断点有 `contentChecksum` 校验和
- `systemPromptCache`: 系统提示的缓存状态和校验和（跨请求稳定 → 说明系统提示没变）
- `latestStableMessageIndex`: 最新的"稳定"消息索引（此索引之前的内容可安全缓存）
- `timeSinceLastInvocation`: 距上次调用的间隔
- `lastCacheIndex`: 最后一次缓存命中的消息索引位置
- `CACHE_CONTROL_TYPE_EPHEMERAL`: 临时缓存（不持久化）

### 对 docs 和代码的影响

| docs 原始描述 | 抓包结论 | 影响 |
|--------------|---------|------|
| `addPromptCacheFields()` 应注入 `cacheRequestOptions` | ❌ 请求体无此字段 | **空实现是正确的** |
| `setCacheControlForMessages` 写入断点 | 断点只在 analytics 事后上报 | 不需要在请求中发送 |
| `systemPromptCache` 写入请求 | 只出现在 analytics | 不需要在请求中发送 |
| Prompt Cache 是客户端控制的 | ❌ 完全由服务端/模型提供商自动管理 | 2API 无需实现缓存控制 |

### sessionId 的角色

所有请求类型（agent/tab/tab_jump/checkpoint）共享同一个 `sessionId: "-3750763034362895579"`。这个 FNV-1a 哈希值可能是服务端关联缓存的 key 之一。

---

## 九、设备指纹与鼠标追踪（已验证不存在）

128 flows 完整分析后确认：

- **没有任何设备指纹上报端点**
- **没有鼠标轨迹、键盘行为数据**
- Tab 请求（无 MCP 工具）中零命中任何设备关键词
- Agent 请求中的 "mouse/keyboard" 命中全部来自 MCP 工具声明文本（如 `mcp_jshook_human_mouse`）
- headers 中无 `Client-Metadata`、`device-fingerprint` 等自定义头

实际发送的设备相关信息仅限于：
- `User-Agent: antigravity/1.20.5 darwin/arm64`
- Unleash register: hostname
- metrics metadata: `ideType=ANTIGRAVITY, ideVersion=1.20.5, platform=DARWIN_ARM64`
- trajectory metadata: 工作区路径、git 仓库信息

docs/11 判定 **"确认不存在此风控机制"** 完全正确。

---

## 十、缓存命中信息的获取方式（2API 可用）

### 缓存命中信息在 SSE 响应中直接返回

**Cache HIT**（每个 SSE chunk 都包含，从第一个 chunk 开始）：
```json
"usageMetadata": {
  "promptTokenCount": 45594,
  "candidatesTokenCount": 176,
  "totalTokenCount": 45770,
  "cachedContentTokenCount": 44908
}
```

**Cache MISS**（`cachedContentTokenCount` 字段不存在）：
```json
"usageMetadata": {
  "promptTokenCount": 40372,
  "candidatesTokenCount": 142,
  "totalTokenCount": 40514
}
```

判定方法：`cachedContentTokenCount` 存在且 > 0 即为缓存命中。

### 缓存自动匹配的因素

| 因素 | 来源 | 作用 |
|------|------|------|
| OAuth token | 鉴权 | 关联到同一账户/项目 |
| project | `loadCodeAssist` 返回 | 可能是缓存命名空间 |
| model | 请求体 `model` 字段 | 每个模型独立缓存池（claude 和 gemini 不共享） |
| sessionId | FNV-1a(device_fingerprint) | 可能辅助关联同一会话 |
| content prefix | systemInstruction + contents | **核心匹配条件**：前缀内容相同则命中 |

### 对 2API 的实际意义

2API 只要做到以下几点，就能自动享受服务端缓存：
1. **正确鉴权** — 有效的 OAuth token + 正确的 project ID
2. **保持 systemInstruction 稳定** — 同一对话内不变
3. **内容增量追加** — 后续请求在前一次的 contents 基础上追加新消息（而非重建）

缓存命中后的实际计费只有增量部分：`promptTokenCount - cachedContentTokenCount`。

### 响应 headers 无缓存信息

响应 headers 中没有缓存相关的特殊头（HIT 和 MISS 的 headers 完全一致）：
```
Content-Type: text/event-stream
Server: ESF
Server-Timing: gfet4t7; dur=1464
```

`Server-Timing` 的 `dur` 值在 HIT（1464ms）时略低于 MISS（1680ms），但差异不大且不可靠，不能作为缓存命中的判据。缓存信息唯一可靠的来源是 SSE body 中的 `usageMetadata.cachedContentTokenCount`。
