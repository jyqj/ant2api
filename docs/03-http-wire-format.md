# HTTP 请求格式与序列化

本文档从逆向工程报告中提取 HTTP 请求格式与序列化相关内容，供 2API 实现参考。

> 阅读约定：
> - **当前 1.20.5 live 行为** 以 `capture-insights-20260312.md` 与 `tools/captures/capture_20260312_*.json` 为准。
> - **静态反编译** 适合恢复 schema/调用链；若与 live 抓包冲突，必须降级成“静态候选”，不能继续写成必发请求面。

---

## 1. HTTP 请求头（setHeaders 分析）

`setHeaders()` (0x1014eefd0, 604 bytes) 的完整逻辑：

1. `GetMetadata()` → 读取一段版本字符串（偏移 `+0x18/+0x20`）
2. `AuthProvider.SetHTTPHeaders()` (vtable `+0x38`) → **空操作**（三个实现都是 4 bytes return）
3. `fmt.Sprintf("%s/%s %s/%s", ...)` → **User-Agent**
   - 第 1 段来自 `GetUserAgentName()`，三个 AuthProvider 都返回 `"antigravity"`
   - 第 2 段来自 Metadata 中的单个版本字符串
   - 第 3/4 段是静态常量 `"darwin"` / `"arm64"`
   - 因而当前静态更支持：`antigravity/<metadata_version> darwin/arm64`
4. `CanonicalMIMEHeaderKey("User-Agent")` → 设置 User-Agent header
5. **仅 POST**（method == `"POST"`, ASCII `0x54534f50`）：
   - `CanonicalMIMEHeaderKey("Content-Type")` → `"application/json"`（16 字节, `0x102043e71`）
6. **关键：** 静态上还能看到 AuthProvider 虚表 `+0x48`（额外 header 设置接口，**不是** `SetHTTPHeaders`），但 2026-03-12 live 样本没有把这条钩子表现成当前核心/控制面的必发 `X-Goog-*` 请求头

### GetUserAgentName — ARM64 反汇编直接确认

三个 AuthProvider 实现的 `GetUserAgentName` 完全相同，均返回 `"antigravity"`：

```asm
; ProductCodeAssistClientAuthProvider.GetUserAgentName (0x1014e1170, 16B)
adrp x0, 0x101fe1000      ; 加载字符串页地址
add  x0, x0, #0x528        ; x0 = 0x101fe1528 → "antigravity"
mov  x1, #0xb               ; x1 = 11 (字符串长度)
ret                          ; 返回 (ptr, len)
```

**因此当前核心层 User-Agent 更支持：** `antigravity/<metadata_version> darwin/arm64`

### 完整请求头清单

| Header | 值 | 设置位置 | 风控等级 |
|--------|-----|---------|---------|
| `Authorization` | `Bearer <OAuth token>` | GetTokenSource() 链 | **致命** |
| `User-Agent` | `antigravity/<metadata_version> darwin/arm64` | setHeaders() fmt.Sprintf | **致命** |
| `Content-Type` | `application/json` | setHeaders() (仅 POST) | **高** |
| `Accept-Encoding` | `gzip` | live 抓包 | **中** |
| `X-Goog-Api-Client` | 历史 startup-style 为 `gl-node/22.21.1`；核心/控制面当前不硬编码该头 | 历史抓包 / 核心链实现 | **高** |
| `X-Goog-User-Project` | 静态/旧路径候选；2026-03-12 live 样本未见 | AuthProvider vtable +0x48 | **候选** |
| `X-Goog-Request-Reason` | 静态候选 | AuthProvider vtable +0x48 | **候选** |
| `x-cloudaicompanion-trace-id` | 静态/错误路径信号；2026-03-12 live 样本未见 | binary strings + error path | **候选** |
| `x-goog-request-params` | 静态/旧路径候选；2026-03-12 live 样本未见 | AuthProvider vtable +0x48 | **候选** |

> **当前 1.20.5 live 收口：** `streamGenerateContent`、`recordCodeAssistMetrics`、`fetchAdminControls`、极简 `loadCodeAssist / fetchAvailableModels / fetchUserInfo` 都只稳定抓到 `Authorization / User-Agent / Content-Type / Accept-Encoding`；流式请求额外有 `Transfer-Encoding: chunked`。

---

## 2. ClientMetadata

由 `buildClientMetadata()` (0x1014f05f0) 构建，附加到所有 Google 后端请求。

### 构建逻辑

1. 调用 `SafeGetMetadata()` 获取当前 Metadata
2. `ide_type = 9`（硬编码 ANTIGRAVITY）
3. 从 Metadata 复制 `ide_version` 和 `plugin_version`
4. Platform 通过 ASCII 比对 os + hardware 字段确定

### 字段定义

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

### IdeType 枚举（extension.js 确认）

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

### Platform 枚举（Ghidra ASCII 比对 + extension.js 确认）

| 值 | 名称 | OS | Arch | Ghidra 验证 |
|----|------|-----|------|------------|
| 0 | PLATFORM_UNSPECIFIED | - | - | 默认 fallback |
| 1 | DARWIN_AMD64 | mac/darwin | 非 arm64 | `0x616d+'c'` 或 `0x77726164+0x6e69` |
| 2 | DARWIN_ARM64 | mac/darwin | arm64 | 同上 + `0x366d7261+'4'` |
| 3 | LINUX_AMD64 | linux | 非 arm64 | `0x756e696c+'x'` |
| 4 | LINUX_ARM64 | linux | arm64 | 同上 + arm64 检查 |
| 5 | WINDOWS_AMD64 | windows | - | 7 字节匹配 |

---

## 3. `X-Goog-Api-Client` 分层结论

`gl-go/%s gccl/%s` 只落在通用 Cloud Go / BigQuery 支线，不属于已闭环的 CodeAssist 主路径 header。`codeassistclient.setHeaders` 主链当前只闭环到 `User-Agent` / `Content-Type`，`gax.XGoogHeader` 也未回连到 `0x1014e****` 这段 CodeAssist 主链地址区间。

### 3.1 CodeAssist 主路径（静态已确认）

| 位置 | 结果 |
|------|------|
| `codeassistclient.(*CodeAssistClient).setHeaders` (`0x1014eefd0`) | `User-Agent = fmt.Sprintf("%s/%s %s/%s", "antigravity", <metadata_version>, "darwin", "arm64")` |
| 同函数 POST 分支 | `Content-Type = application/json` |
| `x-goog-api-client` key (`0x102055982`) | **没有** xref 到 `codeassistclient.setHeaders` |

### 3.2 二进制里确实存在的 Google 库头

- `googleapi/internal/gensupport.SetHeaders` (`0x100fe7f00`) 组装的是 `x-goog-api-client: gl-go/<goVer> gdcl/0.261.0`
- `cloud.google.com/go/bigquery/v1/bigquery.init` (`0x101095a40`) 组装的是 `gl-go/<goVer> gccl/1.72.0`
- `gensupport.(*ResumableUpload).doUploadRequest` (`0x100fe83c0`) 还会格式化 `gccl-invocation-id/%s gccl-attempt-count/%d`

### 3.3 结论

- `gl-go/%s gccl/%s` 存在于二进制，但只属于通用 Cloud Go / BigQuery 支线。
- `codeassistclient.setHeaders` 主链只设置 `User-Agent`，并在 POST 时补 `Content-Type: application/json`。
- `sdk/api/handlers.requestExecutionHeaders(...)` 不透传 `X-Goog-Api-Client`；`AntigravityExecutor.buildRequest(...)` 也不设置该头。
- 启动层（`loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo`）发送 `X-Goog-Api-Client: gl-node/22.21.1`。
- 核心/控制面（`generateContent / streamGenerateContent / countTokens / fetchAdminControls`）不硬编码 `X-Goog-Api-Client`。
- 若必须模拟通用库头，当前静态可提取的版本只有 `gccl/1.72.0`（BigQuery）与 `gdcl/0.261.0`（gensupport）。

## 4. user_agent 三层 UA 交叉验证

`GenerateContentRequest` 包含独立的 `user_agent` protobuf 字段（field 6, bytes），由 `v1internal_prediction_service_go_proto.(*GenerateContentRequest).GetUserAgent` 确认。

Google 后端可以进行**三层 User-Agent 交叉验证**：

| 层 | 来源 | 值 |
|----|------|-----|
| HTTP 头 | `User-Agent` header | `antigravity/<metadata_version> darwin/arm64` |
| Protobuf 体 | `user_agent` (field 6) | protobuf 内嵌 UA 字符串 |
| 审计日志 | `caller_supplied_user_agent` | 请求元数据的 UA |

如果三者不一致，后端可以检测到请求伪造。

---

## 5. X-Goog-* HTTP 头

二进制中确认存在以下 Google API 标准头；但**存在于二进制 ≠ 当前 1.20.5 live 核心层一定发送**：

| 头名称 | 说明 | 风控相关性 |
|--------|------|-----------|
| `X-Goog-Api-Client` | 历史 startup-style 为 `gl-node/22.21.1`；Go 侧 `gccl/1.72.0` / `gdcl/0.261.0` 只属于通用库支线 | **高** — 标识客户端库 |
| `X-Goog-User-Project` | 静态候选；2026-03-12 live 样本未见 | **候选** |
| `X-Goog-Request-Reason` | 静态候选 | **候选** |
| `x-goog-request-params` | 静态候选；2026-03-12 live 样本未见 | **候选** |
| `x-goog-api-key` | API Key 替代认证 | **低** — OAuth 模式下不使用 |
| `x-goog-sherlog-Link` | 调试日志链接 | **低** — 仅调试 |

`X-Goog-User-Project` / `x-goog-request-params` 只保留为静态钩子候选；在 2026-03-12 live 样本里，核心/控制面请求并未出现它们。

### 5.1 x-goog-request-params 精确格式

> **静态格式，仅保留为候选：** 2026-03-12 live 样本没有抓到该头。

```
x-goog-request-params: project=<url.QueryEscape(cloudaicompanion_project)>
```

- 编码方式：`url.QueryEscape`（非 `url.PathEscape`）
- 仅 `project` 参数用于 cloudcode-pa generateContent/streamGenerateContent 路由
- 特殊字符百分号编码：`my-project/123` → `project=my-project%2F123`

### 5.2 完整请求头清单（按风控优先级）

| Header | 值 | 来源 | 风控 |
|--------|-----|------|------|
| `Authorization` | `Bearer <OAuth token>` | GetTokenSource() | **致命** |
| `User-Agent` | `antigravity/<metadata_version> darwin/arm64` | `codeassistclient.setHeaders()` | **致命** |
| `Content-Type` | `application/json` (POST only, 精确 16 字节) | `codeassistclient.setHeaders()` | **高** |
| `Accept-Encoding` | `gzip` | live 抓包 | **中** |
| `Transfer-Encoding` | `chunked`（仅流式请求） | live 抓包 | **中** |
| `X-Goog-Api-Client` | 仅历史 startup-style 确认 `gl-node/22.21.1`；当前 1.20.5 live 核心/控制面未见 | 历史抓包 / 通用库路径 | **高** |
| `X-Goog-User-Project` | 静态候选；当前 live 样本未见 | vtable `+0x48` | **候选** |
| `x-goog-request-params` | 静态候选；当前 live 样本未见 | vtable `+0x48` | **候选** |
| `x-cloudaicompanion-trace-id` | 错误路径/静态候选；当前 live 样本未见 | error path + strings | **候选** |
| `X-Goog-Request-Reason` | 静态候选 | vtable `+0x48` | **候选** |

---

## 6. doRequestAndUnmarshal — 序列化核心

`doRequestAndUnmarshal[go.shape.*uint8]` (0x1014f90b0, 1072B) 是所有 POST 请求的中心函数。ARM64 反汇编揭示了完整的请求-响应流程：

```
doRequestAndUnmarshal(self, authParams..., protoMessage, outputType) → (response, error)

1. protojson.Marshal(protoMessage)
   → 调用 0x1004980b0（protojson.Marshal，默认选项）
   → 失败立即返回错误

2. bytes.NewReader(jsonBytes)
   → 创建 bytes.Reader 包装 JSON 字节

3. postCodeAssistBackendRequest(authParams, apiPath, reader)
   → 调用 0x1014ef230
   → 失败返回错误

4. io.ReadAll(response.Body)
   → 读取完整响应体

5. 检查 HTTP 状态码:
   response.StatusCode == 0xc8 (200)?
   → 仅 200 为成功，其他一律错误

6. [成功路径] protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(body, output)
   → 调用 0x100493c50
   → 反序列化响应 JSON 到 proto 消息

7. [失败路径] 构建错误:
   "Failed to make code assist backend request (%s): %v"
   → %s = API path, %v = 响应详情
```

### 6.1 protojson.Marshal 使用默认选项 → lowerCamelCase
ARM64 反汇编 `protojson.Marshal` (0x1004980b0) 确认：

```asm
; protojson.Marshal 创建全零 MarshalOptions，然后调用 MarshalOptions.marshal
add  x15, sp, #0x68
stp  xzr, xzr, [x15]       ; MarshalOptions bytes 0-15 = 0
stp  xzr, xzr, [x15, #0x10]; MarshalOptions bytes 16-31 = 0
stp  xzr, xzr, [x15, #0x20]; MarshalOptions bytes 32-47 = 0
; 所有选项字段均为零/nil/false
bl   MarshalOptions.marshal
```

Go protojson `MarshalOptions` 全零意味着：

```go
MarshalOptions{
    Multiline:       false,
    Indent:          "",
    AllowPartial:    false,
    UseProtoNames:   false,  // ← 关键：false = 使用 lowerCamelCase
    UseEnumNumbers:  false,  // ← 关键：false = 枚举使用字符串名
    EmitUnpopulated: false,  // ← 零值字段不输出
    EmitDefaultValues: false,
}
```

**这意味着所有请求的 JSON 字段名使用 lowerCamelCase（而非 snake_case）：**

| Proto 字段名 (snake_case) | JSON 字段名 (lowerCamelCase) |
| proto 字段名 | JSON 字段名 | 当前 1.20.5 live |
|---------------------------|------------------------------|------------------|
| `ide_type` | `ideType` | schema/内部对象 |
| `ide_version` | `ideVersion` | schema/内部对象 |
| `device_fingerprint` | `deviceFingerprint` | schema/内部对象 |
| `client_metadata` | `clientMetadata` | schema/内部对象 |
| `generation_config` | `generationConfig` | `request.generationConfig` 已观察到 |
| `max_output_tokens` | `maxOutputTokens` | `request.generationConfig.maxOutputTokens` 已观察到 |
| `cloudaicompanion_project` | `cloudaicompanionProject` | 非当前核心层顶层键 |
| `user_agent` | `userAgent` | 顶层已观察到 |
| `request_type` | `requestType` | 顶层已观察到 |
| `user_prompt_id` | `userPromptId` | **schema-only，live 未观察到** |
| `enabled_credit_types` | `enabledCreditTypes` | **schema-only，live 未观察到** |
| `system_instruction` | `systemInstruction` | `request.systemInstruction` 已观察到 |
| `tool_config` | `toolConfig` | `request.toolConfig` 仅 agent 样本已观察到 |
| `safety_settings` | `safetySettings` | 当前 live 未观察到 |
| `cached_content` | `cachedContent` | 当前 live 未观察到 |
| `session_id` | `sessionId` | `request.sessionId` 已观察到 |

**枚举值使用字符串名（不是数字）：**

| 枚举 | 值 | JSON 序列化 |
|------|-----|-------------|
| IdeType.ANTIGRAVITY | 9 | `"ANTIGRAVITY"` |
| Platform.DARWIN_ARM64 | 2 | `"DARWIN_ARM64"` |

> **⚠️ 二次勘误 — 以下枚举不遵循 protojson 默认序列化规则：**
>
> - **`request_type`** (field 7): schema/wire 上使用**小写字符串**，不是大写枚举名；但当前 1.20.5 live 样本只抓到 `agent / tab / tab_jump / checkpoint`，不要再把 `chat / plan` 写成当前主路径。
> - **`enabledCreditTypes`** (field 8): schema 上使用**整数数组**（如 `[1]`, `[1,2]`），不是字符串枚举名；但当前 2026-03-12 live `streamGenerateContent` 请求体未出现该字段。
> - **`userPromptId`** (field 5): schema key 映射存在，但当前 2026-03-12 live `streamGenerateContent` 请求体未出现该字段。

### 6.2 反序列化：DiscardUnknown = true

```asm
; 0x1014f93ac:
orr  x10, xzr, #0x1
strb w10, [sp, #0xb1]   ; UnmarshalOptions.DiscardUnknown = true
; 0x1014f93d8:
bl   protojson.UnmarshalOptions.unmarshal
```

```go
UnmarshalOptions{
    AllowPartial:   false,  // 所有必需字段必须存在
    DiscardUnknown: true,   // 忽略未知字段（向前兼容）
}
```

### 6.3 错误字符串确认

```
"Failed to make code assist backend request (%s): %v"  (0x10213fa44, 51B)
```

---

## 7. SSE 流式协议

`:streamGenerateContent` 使用 `text/event-stream` + `Transfer-Encoding: chunked`。

`StreamGenerateContent` 使用 **HTTP POST** + **SSE 响应**（而非 WebSocket 或 gRPC 流），与 `GenerateContent` 共享相同的 `setHeaders()` 和 `postCodeAssistBackendRequest` 基础设施。endpoint 参数也已补成直接字面量：`constructCodeAssistEndpointWithParams(...)` 前会先写入 `alt=sse`（`DAT_101f5db41` / `DAT_101f5db44` 直接解出为 `alt` / `sse`），然后再构造 `streamGenerateContent` URL。

### deserializeStreamResponse (0x1014f9a60, 1128B)

ARM64 反汇编确认流式响应处理的完整逻辑：

```
deserializeStreamResponse(response, scanner, outputChannel):
  1. 检查 HTTP 状态码:
     - 200 <= status < 300 → 成功路径
     - 其他 → 错误路径
  2. 成功路径:
     - 获取响应 body (offset +0x40 的 io.ReadCloser)
     - 通过 hash map 查找 Content-Type → 获取 response body reader
     - 创建 bufio.Scanner 包装 body reader
     - 返回 scanner 到调用者进行 SSE 解析
  3. 错误路径:
     - 从响应 headers 提取:
       a. "x-goog-sherlog-Link" (19 bytes) — Google 调试链接
       b. "x-cloudaicompanion-trace-id" (27 bytes) — 请求追踪 ID
     - 读取响应 body → 解析错误信息
     - 构建错误: "failed to read response body: %w"
     - 将 sherlog link、trace-id、response body 存入 response 对象的多个字段
```

**更保守的结论：** 代码里能读取 `x-goog-sherlog-Link` 与 `x-cloudaicompanion-trace-id`，但当前窗口只确认了**非 2xx 错误路径**会消费这些头；2026-03-12 的成功流样本也没有暴露它们。因此不能再写成“每个成功响应都会返回这两个头”。

**补充：** chat 流式路径里，`CodeAssistClient.GetChatMessage.func2` 现在也已给出一个更硬的消费点：它会从 header channel 读取一份 `MIMEHeader`，按 **19-byte key** 做 `MIMEHeader.Get(...)`，随后把结果写入 `api_server_pb.GetChatMessageResponse.sherlog_link(+0xa0/+0xa8)` 并单独送回输出 channel。也就是说，`x-goog-sherlog-Link` 在 chat path 上当前不是“仅供日志打印”，而是会被显式包装成一条 side-channel `GetChatMessageResponse` 消息。

**补充两条边界：**
- `deserializeStreamResponse` 当前只在 **非 2xx** 错误路径里读取 `x-goog-sherlog-Link` / `x-cloudaicompanion-trace-id` 并组错误；现有窗口里没有把成功流内容补写到 `GetChatMessageResponse.provider_assigned_message_id(+0xf8)` 的逻辑。
- 它的 **2xx 成功路径** 也已收死：当前只会把 `response.Body + Header` 包成 `bufio.Scanner`/header wrapper 返回给上游，供后续逐行消费；在这一层没有 `GetChatMessageResponse`、`CompletionDelta` 或其它 protobuf 消息对象的分配/解码，因此也不存在隐藏的 `provider_assigned_message_id` producer。
- `tab-model` 成功路径则单独走 `protojson.Unmarshal(v1internal.TabChatResponse) -> TabChatResponse.response`。若服务端在 `response` 中返回该字段，当前最稳 JSON key 仍是 `providerAssignedMessageId`：proto 字段名已确认是 `provider_assigned_message_id = 24`，而 `protojson` 默认使用 lowerCamelCase。后续按 `delta_tool_calls` 生成的 synthetic 子帧则只是窄字段子集，当前未见 `provider_assigned_message_id` 写入。

### 7.1 SSE 协议精确规格

| 方面 | 规格 |
|------|------|
| Content-Type | `text/event-stream` |
| Transfer-Encoding | `chunked` |
| 行前缀 | `data:` (标准 SSE) |
| 块格式 | 每个 `data:` 行一个完整 JSON 对象（protojson lowerCamelCase） |
| 终止方式 | 连接关闭，**无 `[DONE]`** |
| 多行 JSON | 不存在——每个 `data:` 行是单行 JSON |

**块结构示例：**
```
data: {"candidates":[{"content":{"parts":[{"text":"Hello"}],"role":"model"}}]}

data: {"candidates":[{"content":{"parts":[{"text":" world"}],"role":"model"}}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":2,"totalTokenCount":12}}
```

**解析实现：**
```go
scanner := bufio.NewScanner(response.Body)
for scanner.Scan() {
    line := scanner.Text()
    if strings.HasPrefix(line, "data: ") {
        jsonData := line[6:]
        var chunk GenerateContentResponse
        protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal([]byte(jsonData), &chunk)
    }
}
```

### 7.2 非 200 错误响应格式

标准 Google API 错误格式：

```json
{
  "error": {
    "code": 429,
    "message": "Resource has been exhausted (e.g. check quota).",
    "status": "RESOURCE_EXHAUSTED",
    "details": [{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "rateLimitExceeded", "domain": "googleapis.com"}]
  }
}
```

| HTTP 码 | status | reason | 2API 处理 |
|---------|--------|--------|----------|
| 429 | RESOURCE_EXHAUSTED | rateLimitExceeded | 指数退避重试 |
| 403 | PERMISSION_DENIED | — | 检查 token/配额 |
| 400 | INVALID_ARGUMENT | — | 检查请求格式 |
| 500 | INTERNAL | — | 重试后放弃 |

二进制证据：`rateLimitExceeded` 字符串、`googleapi: Error %d:` 格式。

---

## 8. request_type 枚举映射

`codeassistclient.init` 和 `map.init.0` (0x1014e0450) 初始化了一个全局映射表，对应 `v1internal.GenerateContentRequest` 的 `request_type` 字段（field 7）：

| 枚举值 | 字符串 | 静态用途 | 2026-03-12 live |
|--------|--------|----------|------------------|
| 1 | `"chat"` | 普通聊天 | ❌ 未观察到 |
| 2 | `"context_check"` | 上下文检查 | ❌ 未观察到 |
| 3 | `"plan"` | 计划生成 | ❌ 未观察到 |
| 4 | `"command"` | 命令执行 | ❌ 未观察到 |
| 5 | `"agent"` | Agent 模式 | ✅ 已观察到 |
| 6 | `"eval"` | 评估 | ❌ 未观察到 |
| 8 | `"mquery"` | M-Query 搜索 | ❌ 未观察到 |
| 9 | `"generate_commit_message"` | 提交信息生成 | ❌ 未观察到 |
| 10 | `"checkpoint"` | 检查点 | ✅ 已观察到 |
| 11 | `"fastapply"` | 快速应用 | ❌ 未观察到 |

> 另外两颗 **只在 live 抓包中观察到**、但不在这张静态映射表里的 requestType 是：
> - `tab`
> - `tab_jump`

**注意：** 这张表描述的是静态映射表，不等于当前 1.20.5 live 的完整 requestType 集合。另一层 `api_server_pb.ChatMessageRequestType` 的 descriptor 已确认 `7=ANTIGRAVITY_REVIEW`，因此这里的“缺失 7”不应理解为整个系统没有该枚举值，而是**当前这张静态外层字符串表没有暴露该键**。

**2API 关键：**
- 对当前 1.20.5 live 实现，不要把 `chat / plan` 当成标准聊天 requestType；Fast / Planning 都应发 `agent`
- Tab 补全与 Tab Jump 应分别发 `tab / tab_jump`
- `checkpoint` 是独立后续请求类型

**request_id 纠偏：**
- **当前 1.20.5 live 里，request_id 首段就是 `requestType`**，不是 model name
- `DAT_108eb3ed0` 相关逻辑最多只保留为静态 builder/internal 线索，不能再拿来指导当前 live `request_id` 生成
- `GetImageGeneration` 仍保留专用 `image_gen` builder，这属于独立特例

---

## 9. doRequestAndUnmarshal — 无内置重试（补充）

HTTP 200 是唯一成功状态。无重试，错误直接返回。上层重试配置：

```protobuf
message APIRetryConfig {
  int32 max_retries = ?;
  int32 initial_sleep_duration_ms = ?;
  float exponential_multiplier = ?;
  bool include_error_feedback = ?;
}
```

Tab 退避开关：`tab-backoff-initial-duration-ms`, `tab-backoff-max-duration-ms`, `tab-backoff-multiplier`。

---

## 10. getSessionID — FNV-1a 64-bit 哈希

**关键发现：** `session_id` 通过 FNV-1a 64-bit 哈希生成十进制字符串。

```asm
; FNV-1a offset basis = 0xcbf29ce484222325
mov  x3, #0x2325
movk x3, #0x8422, lsl #16
movk x3, #0x9ce4, lsl #32
movk x3, #0xcbf2, lsl #48
; Loop: XOR byte, multiply by FNV prime 0x100000001b3
; Output: fmt.FormatUint(hash, 10) → 十进制字符串
```

**风控意义：** 2API 不能用随机 UUID 作为 session_id，必须计算 FNV-1a 哈希。
