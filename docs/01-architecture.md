# 架构与通信协议

## 1. 架构

```
┌─────────────────────────────────────────────────────────────────┐
│  Antigravity IDE (Electron, VS Code 1.107.0 fork)              │
│  main.js: machineId, devDeviceId, sqmId, sessionId             │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │  extension.js (google.antigravity)                         │ │
│  │  MetadataProvider: deviceFingerprint = UUID v4             │ │
│  │  协议: Connect RPC / gRPC-Web (本地 socket)               │ │
│  └────────────────────┬───────────────────────────────────────┘ │
│                       │ 本地 RPC                                 │
│  ┌────────────────────▼───────────────────────────────────────┐ │
│  │  language_server_macos_arm (Go 1.27, 151MB)                │ │
│  │                                                             │ │
│  │  metadata_provider.Initialize(metadata)  ← 存储 Metadata   │ │
│  │  codeassistclient.buildClientMetadata()  ← ide_type=9      │ │
│  │  codeassistclient.setHeaders()           ← UA + CT         │ │
│  │  codeassistclient.postCodeAssistBackendRequest()            │ │
│  │      → net/http.Client.do()              ← HTTP REST       │ │
│  └────────────────────┬───────────────────────────────────────┘ │
└───────────────────────┼─────────────────────────────────────────┘
                        │ HTTPS (HTTP/1.1 or HTTP/2, net/http)
                        │ Content-Type: application/json
                        │ Authorization: Bearer <OAuth token>
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│  https://daily-cloudcode-pa.googleapis.com                      │
│  REST: /v1internal:generateContent 等                           │
└─────────────────────────────────────────────────────────────────┘
```

### 关键文件路径

| 组件 | 路径 |
|------|------|
| 主进程 | `Contents/Resources/app/out/main.js` (7.6MB) |
| 核心扩展 | `Contents/Resources/app/extensions/antigravity/dist/extension.js` (3MB) |
| Language Server | `Contents/Resources/app/extensions/antigravity/bin/language_server_macos_arm` (151MB) |
| JetskiAgent UI | `Contents/Resources/app/out/jetskiAgent/main.js` (10.7MB) |

### 1.1 两层协议必须分开模拟

| 层 | 发起方 | 典型接口 | 线索 |
|----|--------|----------|------|
| 历史 startup-style | `extension.js` / `main.js` | `loadCodeAssist`、`fetchAvailableModels`、`onboardUser`（2026-03-06 已抓） | `daily-cloudcode-pa.googleapis.com`；Node.js UA；snake_case metadata；发送 `X-Goog-Api-Client: gl-node/22.21.1` |
| 当前 live 控制/核心层 | `language_server` | `generateContent`、`streamGenerateContent`、`countTokens`、`recordCodeAssistMetrics`、`fetchAdminControls`，以及 2026-03-12 抓到的极简 `loadCodeAssist / fetchAvailableModels / fetchUserInfo` | `protojson.Marshal`、lowerCamelCase+字符串枚举；当前 live 样本只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`，不再把 `X-Goog-*` 写成必发头 |

> 结论：**不能把历史 startup-style、当前 live 核心链、静态 schema 三者混成一套协议。** 2API 需要优先对齐当前 live，再用静态结果补齐未覆盖分支。

---

## 2. 通信协议（已由 Ghidra 确认）

### Language Server → Google Backend: HTTP REST + protojson

Ghidra 反编译 `postCodeAssistBackendRequest` (0x1014ef230) 确认完整调用链：

```
AuthProvider.GetTokenSource()       → 获取 OAuth token
constructCodeAssistEndpoint()       → 拼接 URL
net/http.NewRequestWithContext("POST", url, body)
setHeaders(client, request)         → User-Agent + Content-Type
net/http.Client.do(request)         → 发送 HTTP 请求
```

使用 Go 标准 `net/http` 库，**不是 gRPC**。gRPC 相关代码仅用于 extension.js → language_server 的本地通信。

### REST 端点（完整列表）

| 端点 | 用途 | 方法 |
|------|------|------|
| `/v1internal:generateContent` | 内容生成 | POST |
| `/v1internal:streamGenerateContent` | 流式内容生成 | POST |
| `/v1internal:countTokens` | Token 计数 | POST |
| `/v1internal:fetchAvailableModels` | 获取可用模型 | **POST**（2026-03-06 历史 startup-style 为 `{"project":"..."}` + `gl-node/22.21.1`；2026-03-12 live 还抓到极简 `antigravity/...` surface） |
| `/v1internal:loadCodeAssist` | 初始化（获取 project + user_tier_id） | **POST**（历史 startup-style 为 snake_case metadata；2026-03-12 live 还抓到极简 camelCase metadata） |
| `/v1internal:onboardUser` | 用户注册 | **POST**（startup-layer；body 为 `tierId + metadata{ide_type,ide_version,ide_name,platform}`） |
| `/v1internal:recordClientEvent` | 事件上报 | **POST**（核心控制面；payload 为 `project + ideType + metric.eventType`） |
| `/v1internal:recordCodeAssistMetrics` | 指标上报 | **POST**（schema 上支持多种 event oneof；但当前 2026-03-12 live 样本全部是 `conversationOffered`） |
| `/v1internal:recordSmartchoicesFeedback` | 反馈上报 | POST |
| `/v1internal:recordTrajectoryAnalytics` | 轨迹上报 | POST |
| `/v1internal:fetchUserInfo` | 用户信息 | **POST**（2026-03-12 live 样本请求体是 `{}`；`{"project":"..."}` 仅保留为历史 startup-style 形态） |
| `/v1internal:fetchAdminControls` | 管理控制 | **POST**（2026-03-12 live 样本为 `{"project":"..."}`；旧文档里的 GET 已废弃） |
| `/v1internal:listExperiments` | 实验列表 | GET |
| `/v1internal:listModelConfigsA` | 模型配置 | GET |
| `/v1internal:completeCode` | 代码补全 | POST |
| `/v1internal:generateCode` | 代码生成 | POST |
| `/v1internal:generateChat` | 聊天生成 | POST |
| `/v1internal:streamGenerateChat` | 流式聊天 | POST |
| `/v1internal:internalAtomicAgenticChat` | Agent 聊天 | POST |
| `/v1internal:checkUrlDenylist` | URL 黑名单 | POST |

### 后端环境

| 环境 | URL |
|------|-----|
| Production | `https://cloudcode-pa.googleapis.com` |
| Daily | `https://daily-cloudcode-pa.googleapis.com` |
| Sandbox | `https://daily-cloudcode-pa.sandbox.googleapis.com` |

---

## 3. 完整请求生命周期

### 3.1 启动阶段

```
extension.js:
  MetadataProvider.initialize(context)
    → deviceFingerprint = installationId (UUID v4)
    → getMetadata() → create(MetadataSchema, {...})

  → RPC → language_server:
    metadata_provider.Initialize(metadata)   ← sync.Once 一次性存储
    NewCodeAssistClient(authProvider)         ← 初始化 5 个缓存 (TTL=5min)
    fetchLoadCodeAssistResponse()            ← POST :loadCodeAssist
      → buildClientMetadata()                 ← ide_type=9
      → doRequestAndUnmarshal()
      → updateMetadata(user_tier_id)          ← 动态更新 Metadata
```

### 3.2 API 请求阶段

```
BuildGenerateContentRequest(params)          ← 4064 bytes 巨型函数
  ├── 构建 GenerateContentRequest protobuf
  │   ├── model, contents, generation_config
  │   ├── safety_settings, tools, tool_config
  │   ├── system_instruction, cached_content
  │   └── session_id
  │
  └── postCodeAssistBackendRequest()
      ├── AuthProvider.GetTokenSource()       ← OAuth token
      ├── constructCodeAssistEndpoint()       ← 拼接 URL
      ├── http.NewRequestWithContext("POST", url, body)
      ├── setHeaders()
      │   ├── User-Agent: ideName/version ...
      │   └── Content-Type: application/json
      └── http.Client.do(request)
```

### 3.3 遥测阶段

```
recordCodeAssistMetrics(8 个参数)
  ├── buildClientMetadata()                   ← ide_type=9
  └── POST :recordCodeAssistMetrics
```

---

## 4. constructCodeAssistEndpoint — URL 构建

```
fmt.Sprintf("%s/%s/%s", endpointURL, "/", apiPath)
```

endpoint URL 通过 `AuthProvider.GetEndpointURL()` 获取（即 `cloudcode-pa.googleapis.com`），然后用 `fmt.Sprintf` 拼接路径。

`constructCodeAssistEndpointWithParams` 在此基础上：
1. 解析 URL
2. 遍历参数 map，将所有键值对编码为 URL query parameters
3. 返回完整 URL

---

## 5. 完整 HTTP 请求链路

```
createBaseHTTPClient (0x1014eec50)
  → 创建 Go net/http.Client
  → 配置代理（httpproxy 包）
  → 配置超时（api_server_http_client_timeout_seconds）

doRequestAndUnmarshal[*uint8] (0x1014f90b0)
  → 通用请求函数，所有 REST API 调用使用
  → postCodeAssistBackendRequest / getCodeAssistBackendRequest
  → protojson 反序列化响应
  → 错误处理 + Sentry 上报

setHeaders()
  → User-Agent: antigravity/<metadata_version> darwin/arm64
  → Content-Type: application/json (POST only)
  → 静态上还存在 AuthProvider vtable `+0x48` 的额外 header hook
  → 但 2026-03-12 live 样本未出现 `X-Goog-User-Project / x-goog-request-params / x-cloudaicompanion-trace-id`

printDebugInfo()
  → 响应调试输出
```
