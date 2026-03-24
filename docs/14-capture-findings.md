# mitmproxy 抓包发现

> 来源: `tools/captures/capture_20260306_214253.json` — 87 flows, 6 分钟会话
> 状态: **历史抓包文档**。本页主要保留 2026-03-06 的 Node.js startup-layer + Unleash 发现；当前 1.20.5 核心/控制面 live 基线请以仓库根目录 `capture-insights-20260312.md` 与 `tools/captures/capture_20260312_*.json` 为准。
> 注意：本页出现的 `1.19.6` 版本号、UA、`ide_version` 都是**历史样本**，不要直接拷贝到当前实现。

---

## 1. 架构确认

| 组件 | User-Agent | 目标 | 用途 |
|------|-----------|------|------|
| Node.js 扩展 | `antigravity/1.19.6 darwin/arm64 google-api-nodejs-client/10.3.0` | `daily-cloudcode-pa.googleapis.com` | 启动 API 调用 |
| Electron 浏览器 | `Antigravity/1.107.0 Chrome/142.0.7444.175 Electron/39.2.3` | `antigravity-unleash.goog` | 特性开关 |
| Go LS | `codeium-language-server` | `antigravity-unleash.goog` | 特性开关 (API 调用待确认) |

**关键发现**: Node.js 扩展直接调用 `loadCodeAssist`, `fetchAvailableModels`, `fetchUserInfo`, `cascadeNuxes`。Go LS 的 `generateContent` 等核心 API 调用仅在用户触发操作时发起。

---

## 2. Go LS 构建信息

从 Unleash register 请求获取:

```
platformVersion: go1.27-20260209-RC00 cl/867831283 +86f7959aa6 X:fieldtrack,boringcrypto,simd
platformName: go
sdkVersion: unleash-client-go:4.5.0
appName: codeium-language-server
instanceId: <hostname>
interval: 60
specVersion: 4.3.1
```

- **Go 版本**: `go1.27-20260209-RC00`（Google Blaze 构建，2026-02-09）
- **CL 号**: `867831283`
- **构建标志**: `fieldtrack`, `boringcrypto`（FIPS 兼容）, `simd`
- **Unleash 刷新间隔**: 60 秒

---

## 3. X-Goog-Api-Client（已确认 Node.js 层）

```
X-Goog-Api-Client: gl-node/22.21.1
```

这是 Node.js 启动层请求的值，对应 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo`。Go 侧只静态发现通用库格式 `gl-go/... gccl/...` / `gl-go/... gdcl/...`；核心主链与 `fetchAdminControls` 的真实发送值仍未闭环，当前 2API 实现不对核心链硬编码该头。

---

## 4. loadCodeAssist 完整请求/响应

### 请求

```json
{
  "metadata": {
    "ide_type": "ANTIGRAVITY",
    "ide_version": "1.19.6",
    "ide_name": "antigravity"
  }
}
```

**Host**: `daily-cloudcode-pa.googleapis.com`
**Path**: `POST /v1internal:loadCodeAssist`
**Auth**: `Bearer ya29.a0ATkoC...` (OAuth2 access token)

### 响应

```json
{
  "currentTier": {
    "id": "free-tier",
    "name": "Antigravity",
    "description": "Gemini-powered code suggestions and chat in multiple IDEs",
    "privacyNotice": { "showNotice": true, "noticeText": "..." },
    "upgradeSubscriptionUri": "https://codeassist.google.com/upgrade",
    "upgradeSubscriptionText": "Upgrade to get 1,500 requests per day...",
    "upgradeSubscriptionType": "GDP_HELIUM"
  },
  "allowedTiers": [
    {
      "id": "free-tier",
      "name": "Antigravity",
      "isDefault": true
    },
    {
      "id": "standard-tier",
      "name": "Antigravity",
      "userDefinedCloudaicompanionProject": true,
      "usesGcpTos": true
    }
  ],
  "cloudaicompanionProject": "khaki-federation-50tgx",
  "gcpManaged": false,
  "upgradeSubscriptionUri": "https://codeassist.google.com/upgrade",
  "paidTier": {
    "id": "g1-ultra-tier",
    "name": "Google AI Ultra",
    "description": "Google AI Ultra",
    "upgradeSubscriptionText": "You are subscribed to the best plan."
  }
}
```

**关键字段**:
- `cloudaicompanionProject`: 用于后续所有 API 调用的项目 ID
- `currentTier.id`: `free-tier`
- `paidTier.id`: `g1-ultra-tier`（Google AI Ultra）
- `allowedTiers[1].userDefinedCloudaicompanionProject: true` — 标准层需要用户自带 GCP 项目

---

## 5. fetchAvailableModels 完整模型列表

**Path**: `POST /v1internal:fetchAvailableModels`
**Request**: `{ "project": "khaki-federation-50tgx" }`

| 短名称 | 显示名 | Model 枚举 | API Provider | Model Provider | 支持思考 | 最大 Token | 最大输出 |
|--------|--------|-----------|-------------|---------------|---------|-----------|---------|
| gpt-oss-120b-medium | GPT-OSS 120B (Medium) | MODEL_OPENAI_GPT_OSS_120B_MEDIUM | API_PROVIDER_OPENAI_VERTEX | MODEL_PROVIDER_OPENAI | ✓ (8192) | 114000 | 32768 |
| gemini-3.1-pro-high | Gemini 3.1 Pro (High) | MODEL_PLACEHOLDER_M37 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | ✓ (10001) | 1048576 | 65535 |
| claude-opus-4-6-thinking | Claude Opus 4.6 (Thinking) | MODEL_PLACEHOLDER_M26 | API_PROVIDER_ANTHROPIC_VERTEX | MODEL_PROVIDER_ANTHROPIC | ✓ (1024) | 200000 | 64000 |
| gemini-2.5-flash-thinking | Gemini 2.5 Flash (Thinking) | MODEL_GOOGLE_GEMINI_2_5_FLASH_THINKING | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | ✓ | - | - |
| gemini-2.5-flash-lite | Gemini 2.5 Flash Lite | MODEL_PLACEHOLDER_M19 | API_PROVIDER_INTERNAL | MODEL_PROVIDER_GOOGLE | ✗ | - | - |
| gemini-2.5-flash | Gemini 2.5 Flash | MODEL_GOOGLE_GEMINI_2_5_FLASH | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |
| gemini-3-flash | Gemini 3 Flash | MODEL_PLACEHOLDER_M18 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |
| gemini-3-pro-high | Gemini 3 Pro (High) | MODEL_PLACEHOLDER_M8 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |
| gemini-3.1-pro-low | Gemini 3.1 Pro (Low) | MODEL_CHAT_23310 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |
| gemini-3.1-flash-image | Gemini 3.1 Flash Image | MODEL_PLACEHOLDER_M28 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |
| gemini-3-pro-low | Gemini 3 Pro (Low) | MODEL_PLACEHOLDER_M7 | API_PROVIDER_GOOGLE_GEMINI | MODEL_PROVIDER_GOOGLE | - | - | - |

**注意**: 响应被截断在 ~15KB（已修复 addon，下次可抓完整数据）。完整列表可能有更多模型。

### Tokenizer 类型

已捕获的模型均使用: `LLAMA_WITH_SPECIAL`

### 配额信息

```json
"quotaInfo": {
  "remainingFraction": 1,
  "resetTime": "2026-03-06T17:04:17Z"
}
```

---

## 6. fetchUserInfo（⚠️ 确认为 POST，修正早期文档的 GET 错误）

**Path**: `POST /v1internal:fetchUserInfo`
**Request（2026-03-06 历史样本）**: `{ "project": "khaki-federation-50tgx" }`

> **⚠️ 重要**: 此处是 **2026-03-06 历史 startup-style** 结果。2026-03-12 的当前 live 极简控制面样本里，`fetchUserInfo` 请求体抓到的是 `{}`，因此不要再把 `{"project":"..."}` 写成当前唯一形态。

```json
{
  "userSettings": { "telemetryEnabled": true },
  "regionCode": "US"
}
```

---

## 7. Unleash 特性开关

### 两个独立的 Unleash 实例

| 实例 | API Key | 端点 | 协议 |
|------|---------|------|------|
| Go LS | `*:production.e44558998bfc35ea9584dc65858e4485fdaa5d7ef46903e0c67712d1` | `/api/client/features` | Server-side SDK |
| Extension | `*:production.eb07600f9680e825c582db6570e7e0adf500657b3dc4802625ba4516` | `/api/frontend` | Frontend SDK |

### Extension userId

Extension 使用 **OAuth access token** 作为 Unleash userId:
```
userId: "ya29.a0ATkoCc7Z..."
```

### 关键特性标志配置

#### 模型路由 (api-provider-routing-config)

```json
{
  "model_map": {
    "MODEL_CLAUDE_4_SONNET": {
      "provider_map": {
        "API_PROVIDER_DATABRICKS": { "weight": 100, "cache_ttl_minutes": 5 },
        "API_PROVIDER_OPEN_ROUTER": { "weight": 1, "cache_ttl_minutes": 5 }
      }
    },
    "MODEL_CLAUDE_3_7_SONNET_20250219": {
      "provider_map": {
        "API_PROVIDER_ANTHROPIC_BEDROCK": { "weight": 100, "cache_ttl_minutes": 5 },
        "API_PROVIDER_DATABRICKS": { "weight": 70, "cache_ttl_minutes": 5 }
      }
    },
    "MODEL_CLAUDE_3_5_SONNET_20241022": {
      "provider_map": {
        "API_PROVIDER_ANTHROPIC_BEDROCK": { "weight": 1, "cache_ttl_minutes": 5 }
      }
    },
    "MODEL_GOOGLE_GEMINI_2_5_PRO": {
      "provider_map": {
        "API_PROVIDER_GOOGLE_GENAI_VERTEX": { "weight": 10, "cache_ttl_minutes": 5 },
        "API_PROVIDER_GOOGLE_GEMINI": { "weight": 1, "cache_ttl_minutes": 5 }
      }
    }
  }
}
```

#### 默认模型配置

| 用途 | Feature Flag | Model |
|------|-------------|-------|
| 聊天 | CHAT_MODEL_CONFIG | MODEL_CHAT_11121 |
| Cascade/Agent | cascade-input-model-config | MODEL_CHAT_23310 |
| Supercomplete | USE_SUPERCOMPLETE_MODEL | MODEL_CHAT_10546 |
| 上下文检查 | CHAT_MODEL_CONFIG.context_check_model_name | MODEL_CHAT_11121 |

#### Free 层配置 (CASCADE_FREE_CONFIG_OVERRIDE)

```json
{
  "checkpoint_config": {
    "token_threshold": "30000",
    "max_overhead_ratio": "0.1",
    "moving_window_size": "1",
    "max_token_limit": "45000",
    "enabled": true,
    "checkpoint_model": "MODEL_CHAT_GPT_4O_MINI_2024_07_18"
  },
  "planner_config": { "max_output_tokens": "8192" }
}
```

#### Token 限制 (Unleash 覆盖)

| Model Placeholder | Token Limit |
|-------------------|-------------|
| MODEL_PLACEHOLDER_M19 | 16384 |
| MODEL_PLACEHOLDER_M28 | 10240 |
| MODEL_PLACEHOLDER_M38 | 16384 |
| MODEL_PLACEHOLDER_M39 | 10240 |
| MODEL_GOOGLE_GEMINI_INTERNAL_TAB_FLASH_LITE | 16384 |
| MODEL_CHAT_19040 | 6144 |

#### Prompt 配置 (CUMULATIVE_PROMPT_CONFIG)

```json
{
  "persistent_context_multiplier": 0.33,
  "persistent_active_document_multiplier": 0.5,
  "persistent_open_docs_multiplier": 0.5,
  "persistent_max_tokens_per_open_doc": 2048,
  "persistent_max_ccis_considered": 0,
  "trajectory_context_multiplier": 0.6,
  "trajectory_refresh_threshold_multiplier": 0.9,
  "trajectory_truncation_multiplier": 0.5,
  "ephemeral_context_multiplier": 0.07,
  "intent_reservation_tokens": 512,
  "ephemeral_active_document_multiplier": 0.9
}
```

#### 工具调用系统提示模板 (template__system_prompts__tool_calling)

使用 Go 模板语法，根据模型 ID 生成不同的工具调用指导：

- 对特定 Placeholder 模型 (M27, M25, M24, M23, M22, M15, M30, M32)，添加 "必须使用自定义工具而非 Bash" 的指令
- 支持 trajectory conversion 的 tool response 包裹格式

---

## 8. cascadeNuxes

**Path**: `GET /v1internal/cascadeNuxes`

(具体响应待提取)

---

## 9. 新发现的端点

| 端点 | 方法 | 发现来源 |
|------|------|---------|
| `/v1internal:fetchUserInfo` | POST | 抓包 (新!) |
| `/v1internal/cascadeNuxes` | GET | 抓包 |
| `antigravity-unleash.goog/api/client/register` | POST | Go LS 抓包 (新!) |
| `antigravity-unleash.goog/api/client/features` | GET | Go LS 抓包 (新!) |
| `antigravity-unleash.goog/api/client/metrics` | POST | Go LS 抓包 (新!) |
| `antigravity-unleash.goog/api/frontend` | POST | Extension 抓包 |
| `antigravity-unleash.goog/api/frontend/client/metrics` | POST | Extension 抓包 |

---

## 10. 盲区补全状态

### 已通过二进制分析解决（无需抓包）

| 项目 | 解决方式 | 详见 |
|------|---------|------|
| CompletionMethod / CompletionMode 枚举 | raw descriptor 直接解析：CompletionMethod=5 值，CompletionMode=5 值 | `docs/04-protobuf-schemas.md` / `docs/11-2api-checklist.md` |
| X-Goog-Api-Client 格式 | Node.js 启动层 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo` 抓包确认 `gl-node/22.21.1`；Go 侧只静态确认通用库格式 `gl-go/%s gccl/%s` + `gccl-invocation-id/%s`，而当前 2API 实现已明确不再对核心链硬编码该头 | `docs/03-http-wire-format.md` |
| 核心 `/v1internal:*` 端点集合 | 二进制字符串确认 | `docs/01-architecture.md` / `docs/08-rpc-endpoints.md` |
| MODEL_PROVIDER 等 17 组枚举 | 二进制字符串提取 | doc 15 §5 |
| 完整模型列表 (50+ 非 PLACEHOLDER) | 二进制字符串提取 | doc 15 §6 |
| Proto 包结构 | 二进制类型信息 | doc 15 §4 |

### 仍需抓包确认

本页写作时 `generateContent` 仍缺真实上游抓包；但该结论已被 2026-03-12 的 live 抓包更新。当前若讨论核心/控制面，应直接转到 `capture-insights-20260312.md`。

| 项目 | 触发条件 | 临时方案 | 实际风险 | 证据级别 |
|------|---------|---------|---------|---------|
| generateContent 完整请求体 | 打开文件触发补全/聊天 | 本表已过时，改以 `capture-insights-20260312.md` 为准 | ✅ 已被 2026-03-12 live 抓包覆盖 | 🟢 live + 静态 |
| streamGenerateContent SSE 响应格式 | 同上 | 本表已过时，改以 `capture-insights-20260312.md` 为准 | ✅ 已被 2026-03-12 live 抓包覆盖 | 🟢 live + 静态 |
| X-Goog-Api-Client gccl 精确版本号 | 任意 Go LS API 调用 | 不再硬编码；当前只保留通用库静态值 `gccl/1.72.0` / `gdcl/0.261.0` 作为旁证 | 🟡 中 — Go 核心主链仍未闭环 | 🔴 仍缺成功流抓包 |

Go LS 支持代理环境变量。二进制中同时包含 `http_proxy` 和 `HTTP_PROXY` 字符串，且已确认引入 `httpproxy.FromEnvironment()` / `ProxyFunc()` / `proxyForURL()`；`net/http.DefaultTransport` 默认通过该路径读取代理配置。可通过设置 `HTTPS_PROXY` 将流量导入 mitmproxy。

---

## 11. 抓包盲区与 2API 实测补充

以下关键请求**从未被抓包捕获**，但已通过 2API 实测部分验证：

| 请求 | 抓包状态 | 2API 实测状态 | 证据级别 | 说明 |
|------|---------|-------------|---------|------|
| `generateContent` / `streamGenerateContent` | 本页历史会话中未捕获 | ✅ 已被 `capture_20260312_*.json` 补齐 | ✅ 已有 live upstream | 请转看 `capture-insights-20260312.md` |
| `recordCodeAssistMetrics` | 本页历史会话中未捕获 | ✅ 已被 `capture_20260312_*.json` 补齐 | ✅ 已有 live upstream | 当前 live 57 条全为 `conversationOffered` |
| Go LS `X-Goog-Api-Client` 精确值 | ❌ 未捕获 | — | 🔴 核心主链仍未闭环 | 二进制只见通用库格式/版本，未见主链成功流证据 |

### 2API 实测中发现的与文档推测不符之处

| 文档推测 | 实测结果 | 影响 |
|---------|---------|------|
| `enabledCreditTypes` 使用字符串枚举名 | 若未来某条非当前 live 分支发送该字段，必须使用整数数组 `[1]` 或 `[1,2]`；但当前 1.20.5 live `streamGenerateContent` 未观察到该字段 | **致命** — 字符串名被 API 拒绝 |
| `request_type` 为大写枚举如 `"CHAT"` | 必须使用小写字符串；**但当前 1.20.5 live 标准聊天主路径应使用 `agent`，不是 `chat`** | **高** — 大写被 API 拒绝，且 `chat` 不能当作当前标准聊天主路径 |
| `session_id` 哈希输入为 machineId | 实际输入为 `device_fingerprint` | **中** — 两者都可被接受（后端不验证哈希源），但应使用正确值 |
| `requestId` 为纯 UUID v4 | 实际存在两段 `<normalized(string)>/<uuid>`、高置信度四段 `<normalized(string)>/<epoch_ms>/<string>/<int32>` 与独立 `image_gen/...`；`"agent-<uuid>"` 只剩运行侧观测 | **中** — 单纯“裸 UUID”并不能完整复现原版行为 |
