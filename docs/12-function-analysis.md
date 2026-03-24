# 反编译函数分析详表

> 本文档合并自《Antigravity 完整逆向分析》附录 A/B、各轮详细分析章节及附录 B 补充，统一整理为反编译函数分析详表。

---

## 附录 A: Proto 文件引用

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

---

## 附录 B: 分析的函数清单（Ghidra 反编译 + ARM64 反汇编）

### Ghidra 反编译（20 个函数）

| 函数 | 地址 | 大小 |
|------|------|------|
| metadata_provider.Initialize | 0x100a39880 | 176B |
| metadata_provider.Initialize.func1 | 0x100a39930 | 192B |
| metadata_provider.updateMetadata | 0x100a399f0 | 344B |
| metadata_provider.GetMetadata | 0x100a39b90 | 276B |
| metadata_provider.SafeGetMetadata | 0x100a39d30 | 252B |
| codeassistclient.BuildGenerateContentRequest | 0x1014e9840 | 4064B |
| codeassistclient.setHeaders | 0x1014eefd0 | 604B |
| codeassistclient.postCodeAssistBackendRequest | 0x1014ef230 | 392B |
| codeassistclient.buildClientMetadata | 0x1014f05f0 | 472B |
| codeassistclient.recordCodeAssistMetrics | 0x1014efd20 | 348B |
| codeassistclient.constructCodeAssistEndpointWithParams | 0x1014eee10 | 436B |
| codeassistclient.constructCodeAssistEndpoint | 0x1014eed40 | 196B |
| codeassistclient.onTokenChanged | 0x1014e2600 | 156B |
| codeassistclient.GetOAuthToken | 0x1014e26a0 | 504B |
| codeassistclient.NewCodeAssistClient | 0x1014e2230 | 976B |
| codeassistclient.getCodeAssistBackendRequest | 0x1014ef920 | 340B |
| codeassistclient.fetchLoadCodeAssistResponse | 0x1014f5a00 | 804B |
| ProductCodeAssistClientAuthProvider.SetHTTPHeaders | 0x1014e1410 | 4B |
| StandaloneCodeAssistClientAuthProvider.SetHTTPHeaders | 0x1014e17e0 | 4B |
| CLICodeAssistClientAuthProvider.SetHTTPHeaders | 0x1014e1c80 | 4B |

### ARM64 反汇编（补充）

| 函数 | 地址 | 大小 | 返回值 |
|------|------|------|--------|
| ProductAuthProvider.GetUserAgentName | 0x1014e1170 | 16B | `"antigravity"` (len=11) |
| StandaloneAuthProvider.GetUserAgentName | 0x1014e17b0 | 16B | `"antigravity"` (len=11) |
| CLIAuthProvider.GetUserAgentName | 0x1014e1c50 | 16B | `"antigravity"` (len=11) |
| ProductAuthProvider.GetCAICProject | 0x1014e1020 | 80B | 从 struct field 读取 |
| ProductAuthProvider.GetEndpointURL | 0x1014e1180 | 640B | 动态构建（含 daily/sandbox 判断） |

### 符号分析（关键 protobuf 消息 getter 方法）

| 消息类型 | 关键字段 | 地址范围 |
|---------|---------|---------|
| FetchAdminControlsResponse | 13 字段 (DisableTelemetry → AdminControlsApplicable) | 0x10070f9a0-0x10070fb20 |
| LoadCodeAssistResponse | 11 字段 (CurrentTier → PaidTier) | 0x10070db60-0x10070dca0 |
| FetchUserInfoResponse | 3 字段 (UserSettings, UserTags, RegionCode) | 0x100958530-0x100958580 |
| FetchAvailableModelsResponse | 10 字段 (Models → DeprecatedModelIds) | 0x1014db450-0x1014db5e0 |
| PlanInfo | 20+ 字段 (TeamsTier → CanBuyMoreCredits) | 0x10072ca60-0x10072ccc0 |
| seat_management.User | 30+ 字段 (ApiKey → ReferralCode) | 0x1009e40b0-0x1009e4450 |
| OnboardUserStatus | 4 字段 (StatusCode, DisplayMessage, MessageTitle, HelpLink) | 0x10070d880-0x10070d8e0 |
| CheckUrlDenylistRequest/Response | GetUrl / GetIsDenied | 0x10095c4c0-0x10095c700 |
| CsrfInterceptor | validateRequest + 3 Wrap 方法 | 0x1010f55f0-0x1010f5b80 |

### 代理/Sentry/拦截器/RPC 端点

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| createBaseHTTPClient | Go net/http + httpproxy 代理支持 + 超时配置 | 0x1014eec50 |
| doRequestAndUnmarshal | 通用 REST 请求函数，protojson 解序列化 | 0x1014f90b0 |
| printDebugInfo / printDebugInfoFields | 每次后端请求后调试输出 | 0x1014ef860 / 0x1014ef470 |
| httpproxy 包 | FromEnvironment / ProxyFunc / proxyForURL | vendor/golang.org/x/net/http/httpproxy |
| ExperimentSentryPayload | 4 个 map 采样率字段 + 全局采样率 | codeium_common_pb getter 方法 |
| Sentry 上传函数 | 5 个变体: UploadToSentry* | 0x100849710-0x100849de0 |
| requestIDInterceptor | 3 个 Wrap 方法 (Unary/StreamingClient/StreamingHandler) | 0x1010f5d10-0x1010f60d0 |
| traceTaskInterceptor | 3 个 Wrap 方法 + deferred 清理 | 0x1010f6250-0x1010f6a00 |
| LogErrorsServerInterceptor | logIfNotConnectError + 3 个 Wrap | 0x10165b650-0x10165bd90 |
| NewSentryErrorInterceptor | 构造函数 | 0x10165bd90 |
| RPC 端点 (exa.*) | 70+ 端点，7 个服务 | 二进制字符串提取 |
| cascade_id 分布 | 11+ 消息类型, field 1-7, BidiStream/ClientStream | protobuf tag 分析 |
| user_defined_cloudaicompanion_project | varint field 4, 区分手动/自动项目 | protobuf tag |
| rateLimitExceeded | Google API 429 错误处理 | 二进制字符串 |
| experimentsandconfigs OAuth scope | A/B 实验访问权限 | 二进制字符串 |

---

## 附录 B 补充：会话与配置

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| GetEndpointURL (ARM64) | prod/daily 环境切换 + nil token fallback | 0x1014e1180 (640B) |
| getSessionID (ARM64) | FNV-1a 64-bit hash → decimal string | 0x1014e67c0 (144B) |
| doRequestAndUnmarshal (ARM64) | HTTP 200 only success, no retry | 0x1014f90b0 |
| RequestMetadata (proto tag) | 6 字段含 caller_ip/caller_supplied_user_agent | 二进制 0x1021fec27 |
| GenerationConfig (proto tag) | 18+ 字段含 ThinkingConfig/RoutingConfig/ResponseStyle | 二进制 proto tags |
| ThinkingConfig (proto tag) | thinking_budget/min_thinking_budget/supports_thinking | 二进制 0x1021e612f |
| UsageMetadata (proto tag) | 7 字段含 thoughts_token_count/cached_content_token_count | 二进制 0x1021ba0d5 |
| FunctionCallingConfig (proto tag) | parallel_function_call_config + FC_PARALLEL | 二进制 0x102257fbe |
| ProductEventType / sendAnalyticsAction | 扩展侧 29 种 `ProductEventType` 统一经 `sendAnalyticsAction(eventName,payload,durationMs,experiments)`；显式 payload 仅稳定命中 `source/reason`；宿主 workbench 另有 22 处直发，稳定 payload 家族含 `recentFolder* / workspace_* / plugin_id / extensionIds / page/carouselStep / settingId / artifact_*` | extension.js / workbench 静态提取 |
| Connect RPC 传输 (extension.js) | useBinaryFormat:true, httpVersion:"2" | extension.js |
| SSE 流式 | text/event-stream + chunked | 二进制 0x102055652 |
| APIRetryConfig (proto tag) | max_retries + exponential_multiplier | 二进制 0x1022e0eaa |
| thought_signature | skip_thought_signature_validation | 二进制 0x1020fa1e9 |
| BYOM 模型 | MODEL_GOOGLE_GEMINI_INTERNAL_BYOM/INFINITY | 二进制 0x1020fbfa2 |

---

## 附录 B 补充：流式请求与记录

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| StreamGenerateContent (ARM64) | HTTP POST + SSE 响应，7 个 yieldError 变体 | 0x1014eb5a0 (2464B) |
| fetchPeopleInfo (ARM64) | OAuth HTTP GET → status 200 → JSON parse | 0x1014f53c0 (1472B) |
| GetUserStatus (ARM64) | 聚合 3-4 个缓存响应，含 has_used_antigravity | 0x1014f61f0 (652B) |
| gax.XGoogHeader (ARM64) | 通用库路径存在 `gl-go/%s gccl/%s` 格式构建，不要直接当作 CodeAssist 主链 header | 0x100fe2280 |
| v1internal GenerateContentRequest | 8 字段：project/request_id/request/model/user_prompt_id/user_agent/request_type/enabled_credit_types（schema 级字段面；当前 1.20.5 live 请求体未必全部出现） | proto tags + getter 方法 |
| aiplatform.master GenerateContentRequest | 15 字段含 model_armor_config/service_account/session_id/uniserve_endpoint_override | proto tags + getter 方法 |
| GenerationConfig 精确字段号 | 27 个字段，含 temperature=1, top_p=2, thinking_config=25, model_config=27 | proto tags |
| RecordAnalyticsEventRequest | event_name=1, metadata=2, extra=3(map), experiments=4(map) | proto tags + getter 方法 |
| RecordCascadeUsageRequest | 6 字段含 prompt_credits_used=4, flow_credits_used=5, planner_mode=6 | proto tags + getter 方法 |
| RecordChatRequestRecordRequest | 9 字段含 chat_request=2, start/end_time, request_uid=9 | proto tags + getter 方法 |
| RecordTrajectorySegmentAnalyticsRequest | 4 字段含 trajectory_segment=2, start_step_index=3 | proto tags + getter 方法 |
| RecordTrajectorySegmentEventsRequest | 5 字段含 trajectory_id=2, event_type=3, records=4 | proto tags + getter 方法 |
| KnowledgeBaseService | 6 个端点含 IngestJiraData, IngestGoogleDriveData | RPC path 提取 |
| ModelManagementService | UpdateInferenceServer | RPC path 提取 |
| IndexService | GetEmbeddingsForCodeContextItems | RPC path 提取 |
| has_used_antigravity | GetUserStatus 响应字段，byte offset +0x9 | ARM64 反汇编 |
| enabled_credit_types | Credits.CreditType 枚举，field 8 in v1internal（schema-only；当前 1.20.5 live 未观察到） | proto tags |
| OAuth scopes | userinfo.email + userinfo.profile + cloud-platform | 二进制字符串 |

---

## 附录 B 补充：拦截器与 Unleash

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| CsrfInterceptor.validateRequest (ARM64) | header=`x-codeium-csrf-token`，memequal 比较，3 种返回路径 | 0x1010f5b80 (396B) |
| computeApiKeyFromMetadata (ARM64) | vtable +0x18 调用，offset +0xe0 提取 api_key | 0x10165bef0 (240B) |
| uploadToSentryAndEncodeError (ARM64) | "an internal error occurred (error ID: %s)"，检查 disable_telemetry | 0x10165bfe0 (908B) |
| NewSentryErrorInterceptor (ARM64) | 构建拦截器结构，配置 RPC 方法列表 | 0x10165bd90 (336B) |
| InitializeUnleash (ARM64) | sync.Once，URL + API key 硬编码 | 0x100a3a9e0 |
| InitializeUnleash.func1 (ARM64) | Unleash 客户端创建，WithUrl/WithAppName/WithListener/WithRefreshInterval/WithHttpClient/WithCustomHeaders | 0x100a3aa90 |
| setContextFields (ARM64) | 原子 CAS 更新，7 个上下文字段写入 | 0x100a3a1c0 (336B) |
| handleUnleashProxy (ARM64) | /proxy/unleash* 路径代理，OPTIONS 预检，CORS 头 | 0x10197b850 |
| sendStreamRequest (ARM64) | 错误包装 "request failed: %w" | 0x1014f9970 (240B) |
| deserializeStreamResponse (ARM64) | status 200-299 判断，提取 x-goog-sherlog-Link + x-cloudaicompanion-trace-id | 0x1014f9a60 (1128B) |
| RequestIDFromContext (ARM64) | context.Value 提取，失败 panic | 0x1010f61b0 (144B) |
| validateInterceptor.WrapUnary (ARM64) | proto 消息验证 | 0x10165d120 |
| Unleash API key (prod) | `*:production.e44558998bfc35ea9584dc65858e4485fdaa5d7ef46903e0c67712d1` | 二进制字符串 |
| Unleash API key (dev) | `*:development.252d370cf3dda8a1e8e892c5df76594b9a3d0b4427cab3fde64d7c8b` | 二进制字符串 |
| Unleash URL | `https://antigravity-unleash.goog/api/` | 二进制字符串 |
| UnleashContext proto | user_id=1, session_id=2, properties=3(map) | proto tags + getter |
| GetUnleashContextFieldsResponse | load_score=1, country=2, continent=3, time_zone=4 | proto tags + getter |
| DisableUnleash | UserSettings field 38，布尔值 | proto tag |
| Google 内部 gRPC 端点 | PredictionService/GenerateContent, CloudCode/RecordClientEvent, JetskiService/GetHealth | 二进制字符串 |

---

## 附录 B 补充：缓存与请求校验

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| Cache.Get (ARM64) | 三态状态机：miss→forceRefresh, fresh→return, stale→return+backgroundRefresh | 0x1014f89d0 (604B) |
| backgroundRefresh (ARM64) | runtime.newproc 异步 goroutine，非阻塞 | 0x1014f8c10 (160B) |
| backgroundRefresh.func1 (ARM64) | 调用 forceRefresh，失败日志 "Failed to refresh cache in background: %v" | 0x1014f8cb0 (188B) |
| forceRefresh (ARM64) | sync.Mutex + sync.Once.Do，atomic.CompareAndSwap 更新 | 0x1014f8d70 (272B) |
| ClearAndRefresh (ARM64) | atomic.Store(nil) + backgroundRefresh | 0x1014f8970 (96B) |
| createBaseHTTPClient (ARM64) | strings.Contains("https://localhost") → InsecureSkipVerify | 0x1014eec50 (228B) |
| doGetAndUnmarshal (ARM64) | 仅 HTTP 200 成功，错误: "Failed to make code assist backend request: %v" | 0x1014f9520 |
| urlContainsEndpoints (ARM64) | 遍历端点数组，strings.Contains 匹配 | 0x1014ef3c0 (128B) |
| printDebugInfo (ARM64) | 提取 x-cloudaicompanion-trace-id + x-goog-sherlog-Link | 0x1014ef860 (156B) |
| printDebugInfoFields (ARM64) | 格式化 "URL: %s" + " Trace: 0x%s" | 0x1014ef470 |
| init (ARM64) | regexp.Compile("<tool_code>") + error string + subagent 注册 | 0x1014e01c0 |
| map.init.0 (ARM64) | request_type 静态枚举映射（10 个值：chat/plan/command/agent/eval/mquery 等；当前 1.20.5 live 只实际观察到 `agent/tab/tab_jump/checkpoint`） | 0x1014e0450 |
| CacheControlType enum | UNSPECIFIED=0, EPHEMERAL=1 | 二进制字符串 |
| PromptCacheOptions proto | type=1 (CacheControlType enum) | proto struct tag |
| CacheBreakpointMetadata proto | index=1, options=2, content_checksum=3 | proto struct tag |
| CacheRequestOptions proto | enabled=1, cache_breakpoint_indices=2 | proto struct tag |
| CommandPromptCacheConfig proto | max_tracked_files=1, max_cache_age_seconds=2 | proto struct tag |
| ApiProviderConfig proto | cache_ttl_minutes=2 | proto struct tag |
| GetCompletionsRequest proto | disable_cache=8 | proto struct tag |
| ModelUsageStats proto | cache_write_tokens=4, cache_read_tokens=5 | proto struct tag |
| UserSettings proto | cached_cascade_model_configs=52, cached_cascade_model_sorts=53 | proto struct tag |

---

## 附录 B 补充：v1internal 与序列化

| 分析对象 | 关键发现 | 地址/来源 |
|---------|---------|---------|
| doRequestAndUnmarshal (ARM64) | protojson.Marshal 默认选项 → lowerCamelCase + 字符串枚举；protojson.Unmarshal DiscardUnknown=true；HTTP 200-only | 0x1014f90b0 (1072B) |
| protojson.Marshal (ARM64) | MarshalOptions 全零：UseProtoNames=false, UseEnumNumbers=false, EmitUnpopulated=false | 0x1004980b0 |
| GenerateContent (ARM64) | getCAICProject→project, GetUserAgentName→user_agent, protojson.Marshal(v1internal), POST "generateContent" | 0x1014ed3d0 (1376B) |
| GetChatMessage (ARM64) | 5 闭包，bot-%s 格式化，IsEval 检查，Tab 补全路径，Unleash wrapper，GetStopPatternsForModel | 0x1014e52d0 (1904B) |
| savingTokenSource.Token (ARM64) | CAS 锁 + memequal 比较 AccessToken + onTokenChanged 回调 + savedToken 缓存 | 0x1014f38f0 (576B) |
| GetStreamingExternalChatCompletions (ARM64) | BYOM 闭包构造器，15+ 捕获变量，goroutine 启动 | 0x1014ea820 (448B) |
| fetchAvailableModels (ARM64) | **POST**（非 GET！），getCAICProject + doRequestAndUnmarshal, API path "fetchAvailableModels" | 0x1014f07d0 (252B) |
| modelDetailsToClientModelConfig (ARM64) | 10+ 字段提取（bool, int32, string, float32, pointer），模型配置转换 | 0x1014f08f0 |
| getCAICProject | 获取 cloudaicompanion_project | 0x1014f5d70 |
| getChatMessageTabModel | Tab 补全专用模型路径 | 0x1014ec5d0 |
| chat_utils.GetStopPatternsForModel | 模型专属停止序列 | 0x100a5a650 |
| unleash.NewUnleashWrapper | 每次聊天创建 Unleash 包装器 | 0x100a3bbb0 |
| "Failed to make code assist backend request (%s): %v" | doRequestAndUnmarshal 错误格式 | 0x10213fa44 (51B) |
| "failed to generate content: %s, body: %s" | GenerateContent 错误格式 | 0x10211db4a (40B) |
| "GetChatMessage request with modelinfo: %v" | GetChatMessage 日志 | 0x10212197d (41B) |
| "Model %v requires model info override" | GetChatMessage 错误 | 0x102110c7a (37B) |
| "bot-%s" | GetChatMessage bot 名格式化 | 0x101f7a03e (6B) |
| "Failed to save refreshed token: %v" | savingTokenSource 错误 | 0x1021019f8 (34B) |
| "fetchAvailableModels" | fetchAvailableModels API 路径 | 0x10207f473 (20B) |
| "generateContent" | GenerateContent API 路径 | 0x102032a47 (15B) |

---

## 详细分析章节

### 17.2 fetchLoadCodeAssistResponse — 初始化握手深度分析

此函数 (0x1014f5a00, 804B) 是关键的初始化握手流程：

1. 创建 `LoadCodeAssistRequest` 对象
2. 设置 `ide_type = 9` (ANTIGRAVITY)，这是硬编码 `*(undefined4 *)(iVar8 + 8) = 9`
3. 通过 auth provider 获取认证头
4. 调用 `doRequestAndUnmarshal` 发送 POST 请求
5. 从响应中提取 `user_tier_id`（field 0x78 的嵌套字段）
6. 如果初次失败，检查响应中是否有 redirect/subscription 信息（字段 0x28 -> 0x08）
7. 如有 redirect 信息，构造新的请求重试（二次握手）
8. 最终将 `user_tier_id` 通过 `SetUserTierID` 回调更新到全局 metadata

**注意：** 此函数存在二次握手机制——如果首次请求返回了某种重定向/订阅信息，客户端会重新构建请求再次调用。

### 17.4 recordCodeAssistMetrics — 指标上报流程

```
buildClientMetadata() → getCAICProject() → 构建 RecordCodeAssistMetricsRequest → doRequestAndUnmarshal()
```

此函数接收 8 个参数，将补全指标（接受/拒绝/忽略等）打包为请求：
- `param_1`: client 指针
- `param_2-param_8`: 各种指标数据（completion_id, accepted, latency 等）

请求体包含：
- `ClientMetadata` (field ~0x10)
- `cloudaicompanion_project` (field 0x08)
- 各指标数据（field 0x18-0x40）

### 17.5 getCodeAssistBackendRequest — GET 请求构建

此函数为 GET 类请求构建 HTTP 请求对象：
1. 创建 `onTokenChanged` 回调闭包
2. 通过 auth provider 获取 HTTP client（含 OAuth token）
3. 构造 `http.NewRequestWithContext` (GET 方法, `&DAT_101f5da69` = "GET" 的前3字节)
4. 调用 `setHeaders()` 设置请求头
5. 通过 `http.Client.do()` 发送请求
6. 调用 `printDebugInfo` 记录调试信息

### 20.10 printDebugInfo — 请求级调试输出

```
printDebugInfo (0x1014ef860)       → 每个后端请求后调用
printDebugInfoFields (0x1014ef470) → 打印具体响应字段

// 调用位置
postCodeAssistBackendRequest() → printDebugInfo(response, request, url, debug_flag)
getCodeAssistBackendRequest()  → printDebugInfo(response, request, url, debug_flag)
```

`printDebugInfo` 在每次后端请求后被调用，打印响应细节。第四个参数来自 struct offset +0x40，是一个 debug 开关标志。

### 21.1 GetEndpointURL — ARM64 反汇编确认环境切换 (0x1014e1180, 640B)

`ProductCodeAssistClientAuthProvider.GetEndpointURL` 动态切换端点：

```
GetEndpointURL():
  tokenInfo := getTokenInfo(self.field0)
  if tokenInfo == nil:
    log("OAuth token info is nil — using endpoint URL: %s", self.endpointURL)
    return self.endpointURL
  url := self.endpointURL   // struct +0x38
  flag := self.evalFlag      // struct +0x40
  if url == "https://daily-cloudcode-pa.googleapis.com" && flag:
    return "https://cloudcode-pa.googleapis.com"   // daily → prod
  if url == "https://cloudcode-pa.googleapis.com" && !flag:
    return "https://daily-cloudcode-pa.googleapis.com"  // prod → daily
  return url
```

| 地址 | 长度 | 字符串 |
|------|------|--------|
| 0x102121954 | 41 | `https://daily-cloudcode-pa.googleapis.com` |
| 0x102106cc1 | 35 | `https://cloudcode-pa.googleapis.com` |
| 0x10213d2ef | 50 | `OAuth token info is nil — using endpoint URL: %s` |

### 22.9 StreamGenerateContent 实现分析 (0x1014eb5a0, 2464B)

ARM64 反汇编确认 `StreamGenerateContent` 是 codeassistclient 中最复杂的函数之一：

1. **参数处理**: 接收 4 个核心参数（self / ctx / request / streamObj）
2. **`request_id` 写入点已确认**: 该路径会把格式化后的 ID 写入外层 `v1internal.GenerateContentRequest.request_id`；规范结论统一见 `docs/02-authentication.md` 第 9 节
3. **project 注入**: `0x1014f5d70` 实际是 `getCAICProject()`，不是发送函数；发送仍走共享的后端请求基础设施
4. **响应存储**: 将响应存到 `streamObj` 的多个字段（`+0x10`, `+0x30`, `+0x38`, `+0x50`, `+0x58`）
5. **回调调用**: 通过 vtable `+0x38` 调用 auth provider 方法
6. **迭代器模式 + SSE**: 使用 `yieldErrorAndEndIterator` 函数族处理错误，底层仍是 `text/event-stream` + `Transfer-Encoding: chunked`；并且 `constructCodeAssistEndpointWithParams(...)` 前会显式写入 query 参数 `alt=sse`

**关键发现：** `StreamGenerateContent` 使用 **HTTP POST** + **SSE 响应**（而非 WebSocket 或 gRPC 流）；`request_id` 的具体生成分支不再在本章重复展开。

### 22.10 fetchPeopleInfo 实现分析 (0x1014f53c0, 1472B)

```
fetchPeopleInfo():
  1. 通过 AuthProvider vtable +0x28 获取 HTTP client
  2. 构建请求 URL（字符串 0x10212f7c6, 45 bytes = 可能是 people API 端点）
  3. 发送 GET 请求
  4. 检查 HTTP status == 200 (0xc8)
  5. 若 200: 从响应 body 解析 JSON（.GetAccessToken() + 类型转换）
  6. 若非 200: 构建错误消息（0x1020e0bbb, 29 bytes = "people API request failed: %d" 类似格式）
  7. 返回 peopleAPIUserInfo 结构
```

**OAuth scopes 确认:**
- `https://www.googleapis.com/auth/userinfo.email`
- `https://www.googleapis.com/auth/userinfo.profile`

### 22.11 GetUserStatus 实现分析 (0x1014f61f0, 652B)

`GetUserStatus` 构建一个包含多个子结构的响应：

```
GetUserStatus(self, ctx, request):
  1. 调用 self.seatManagement.GetUserStatus()  (offset +0x28, vtable)
     → 返回 UserStatus (含 is_disabled, is_blocked 等)
  2. 调用 self.cache[loadCodeAssist].Get()  (offset +0x18, vtable)
     → 返回 LoadCodeAssistResponse
  3. 调用内部函数 (0x1014f1aa0)
     → 可能获取 PlanInfo 或 quota 信息
  4. 调用 self.cache[fetchUserInfo].Get()  (offset +0x30, vtable)
     → 返回 FetchUserInfoResponse
  5. 构建 GetUserStatusResponse:
     - user_status.is_disabled = !response1.field[+0x8]  (取反)
     - user_status.has_used_antigravity = response1.field[+0x9]
     - user_status.plan_info = response3.field[+0x78]
     - user_status.user_settings = response2 的相关字段
     - user_status.user_memories = 对应字段
     - 设置 is_enabled 标志 (+0xd8 = true)
  6. 创建 serialized response object
```

**关键发现：** `GetUserStatus` 聚合了 3-4 个后端缓存的响应，包括 `SeatManagement.GetUserStatus`, `LoadCodeAssist`, 内部函数, 和 `FetchUserInfo`。结果包含 `is_disabled` (取反逻辑)、`has_used_antigravity`、`plan_info`、`user_memories` 等关键风控字段。

### 24.9 createBaseHTTPClient — TLS 配置（0x1014eec50, 228B）

```
createBaseHTTPClient(endpointURL):
  1. strings.Contains(endpointURL, "https://localhost")
  2. if contains:
       Transport.TLSClientConfig.InsecureSkipVerify = true  (offset +0xa0 set to 1)
  3. else:
       Transport.TLSClientConfig.InsecureSkipVerify = false
  4. 创建 http.Transport + DialContext 设置
  5. 返回 http.Client
```

**风控意义：** LS 对 localhost 端点跳过 TLS 验证。对远程 `cloudcode-pa.googleapis.com` 使用严格 TLS。2API 不应修改 TLS 行为。

### 24.10 doGetAndUnmarshal — GET 请求流程（0x1014f9520）

与 `doRequestAndUnmarshal`（POST）共享的行为：
- 调用内部 GET 函数（0x1014ef920）
- 响应状态检查：**仅 HTTP 200 为成功**（`cmp x10, #0xc8`）
- 非 200 响应：构造错误 `"Failed to make code assist backend request: %v"`
- 错误路径提取 trace headers

### 24.11 printDebugInfo — 响应调试信息提取（0x1014ef860, 156B）

每次后端请求完成后调用，从响应头提取：

| 头名称 | 长度 | 用途 |
|--------|------|------|
| `x-cloudaicompanion-trace-id` | 27B | 分布式追踪 ID |
| `x-goog-sherlog-Link` | 19B | Google Sherlog 调试链接 |

格式化为日志：`"URL: %s"` + `" Trace: 0x%s"`

### 24.12 urlContainsEndpoints — URL 匹配逻辑（0x1014ef3c0, 128B）

```
urlContainsEndpoints(url, urlLen, endpointArray, arrayLen) → bool:
  for each endpoint in endpointArray:
    if strings.Contains(url, endpoint):
      return true
  return false
```

用于判断请求 URL 是否匹配特定后端端点列表，可能影响请求的特殊处理逻辑。

### 24.14 init 函数静态初始化（0x1014e01c0）

`init` 函数执行以下初始化：
1. `regexp.Compile("<tool_code>(\\s*)<\\/tool_code>")` — 工具代码解析正则
2. 初始化全局错误字符串 `"failed to make code assist backend request"` (42B)
3. 调用 `map.init.0` 初始化 request_type 映射表
4. 调用 `map.init.1` 初始化其他全局映射
5. 注册 `"browser_subagent"` (20B) 和 `"knowledge_subagent"` (18B) 子 agent 类型

---

### 25.2 GenerateContent — v1internal 包装与请求组装

`GenerateContent` (0x1014ed3d0, 1376B) 是非流式内容生成的入口函数。

```
GenerateContent(self, authParams, config, v1internal_request) → (response, error)

1. 模型配置查找
   → 从全局 map (0x108eb3ed0) 查找模型配置
   → 更新请求对象的模型参数

2. getCAICProject() (0x1014f5d70)
   → 获取 cloudaicompanion_project
   → 存入 v1internal 请求 (project 字段)

3. AuthProvider.GetUserAgentName() (vtable fun[4])
   → 返回 "antigravity" (11B)
   → 存入 v1internal 请求 (user_agent 字段)

4. 清理内部请求字段
   → 内部 aiplatform.master.GenerateContentRequest 的某些字段被清零

5. protojson.Marshal(v1internal_request)
   → 序列化整个 v1internal 包装请求（含内嵌的 aiplatform.master 请求）

6. postCodeAssistBackendRequest(authParams, "generateContent", body)
   → API 路径: "generateContent" (15B, 0x102032a47)
   → POST 请求

7. HTTP 200 检查 → 成功/失败分支
   [成功] protojson.Unmarshal(body, &response) → DiscardUnknown=true
   [失败] "failed to generate content: %s, body: %s" (0x10211db4a, 40B)
```

**v1internal.GenerateContentRequest 的字段装配顺序（从反汇编确认）：**

| 步骤 | 字段 | 来源 |
|------|------|------|
| 2 | `project` (field 1) | `getCAICProject()` 返回 |
| 3 | `user_agent` (field 6) | `AuthProvider.GetUserAgentName()` → `"antigravity"` |
| 输入 | `request` (field 3) | 调用者传入的 `aiplatform.master.GenerateContentRequest` |
| 输入 | `model` (field 4) | 调用者传入 |
| 输入 | `user_prompt_id` (field 5) | 调用者传入（schema-only；当前 1.20.5 live 未观察到） |
| 输入 | `request_type` (field 7) | 调用者传入 |
| 输入 | `enabled_credit_types` (field 8) | 调用者传入（schema-only；当前 1.20.5 live 未观察到） |

> `request_id` 主路径结论已前移到 `docs/02-authentication.md` 第 9 节；本章只保留“该字段确由 `StreamGenerateContent` 写入”的函数级证据。

- **`BuildGenerateContentRequest` 已直接给出内层 model 字符串的选择规则：** 它会先取一颗 `ModelInfo` 指针，再读 `chat_model_name(+0x60/+0x68)`；若该字符串长度为 0，则回退 `model_name(+0x38/+0x40)`，随后把选中的这组 string 写进下游请求构造路径。因此更稳的静态解释不是“也许要改成完整 resource path”，而是**内层 `aiplatform.master.model` 取 `ModelInfo.chat_model_name`，为空时再回退 `ModelInfo.model_name`**。
- **同一函数里，`ModelInfo` 的 formatter / templater / thinking 也开始落地：** `BuildGenerateContentRequest` 还会直接读取 `tool_formatter_type(+0x78)` 与 `prompt_templater_type(+0x74)` 去查两张映射表；其中一条分支会在 formatter 映射结果为 `agent` 时再走一层 templater 选择。后半段又直接读取 `thinking_budget(+0x7c)` 与 `min_thinking_budget(+0x80)`：前者被写入新建配置对象，后者为 0 时会把相关开关清掉，非 0 时则把对应位设为 1。也就是说，这里已经不是抽象的“模型配置对象”，而是**真实参与 inner request model 选择、formatter/templater 分支和 thinking config 组装**的 `ModelInfo` 实体。

### 25.3 GetChatMessage — 主要聊天路径

`GetChatMessage` (0x1014e52d0, 1904B) 是主聊天 API 路径，含 5 个闭包子函数。

```
GetChatMessage(self, authParams, config, chatRequest) → (iterator, error)

1. 上下文初始化 + defer 设置

2. 格式化 bot 名: fmt.Sprintf("bot-%s", ...)

3. 分配通道/WaitGroup (cap=100, 1, 1)

4. 读取 chatRequest.request_type (offset +0x3c, int32)

5. AuthProvider.IsEval() (vtable fun[5], offset +0x40)
   → 若 IsEval=true: 特殊模型覆盖逻辑
     → 读取 chatRequest.field[0x38] (model override)
     → strings.Index 检查模型是否需要覆盖

6. 遍历 chatRequest.plugins (offset +0x20, length +0x28)
   → 对每个 plugin 执行处理

7. 检查 chatRequest.field[0x30] == 1
   → 若 == 1: 调用 getChatMessageTabModel()
     → 使用 Tab 补全专用模型（不走 GenerateContent 路径）

8. 日志: "GetChatMessage request with modelinfo: %v"

9. 检查当前 ModelInfo.kind == `0x146` (326)
   → 该值现已从 `codeium_common_pb.Model` 枚举表闭环到 `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM`
   → 命中时进入额外的 BYOM merge / override 辅助路径

10. 错误路径: "Model %v requires model info override"（override 为空时触发）
   → 继续追 `0x146` 关联对象后，可见短字符串字段为 `LLAMA_WITH_SPECIAL`
   → 其 nested payload 是 `You are Cascade...` / `Exclusively available in Windsurf...` 两段系统提示语片段
   → 因此这条 BYOM 对象链更像 prompt/templater 配置，不应直接当作内层 `model` 的短 ID 真值

11. unleash.NewUnleashWrapper() — 创建 Unleash 特性标志包装器

12. chat_utils.GetStopPatternsForModel() — 获取模型专属停止序列

13. 构建流式闭包 → 捕获所有上下文变量 → 返回迭代器
```

**关键发现：**
- Tab 补全走 `getChatMessageTabModel` 独立路径（`chatRequest.field[0x30] == 1`）
- `Model` 枚举 `326 (0x146 = MODEL_GOOGLE_GEMINI_INTERNAL_BYOM)` 触发 BYOM 特例路径；旧的“request_type 326”说法已作废
- 每次聊天都创建 `Unleash wrapper` 用于特性标志检查
- 每个模型有专属停止序列（`GetStopPatternsForModel`）

### 25.4 API Server 请求体骨架 — 按包收紧

这里用二进制 strings 直接把缓存相关请求体拆到了具体包，不再把 `chat_pb` / `api_server_pb` / `cortex_pb` 混在一起。

**注意：二进制里同时存在两个同名消息：**
- `exa.chat_pb.GetChatMessageRequest`：更偏领域模型/聊天配置，字段可见 `metadata`, `chatMessages`, `activeDocument`, `openDocumentUris`, `workspaceUris`, `activeSelection`, `contextInclusionType`, `chatModel`, `systemPromptOverride`, `chatModelName`, `enterpriseChatModelConfig`, `experimentConfig`
- `exa.api_server_pb.GetChatMessageRequest`：`ApiServerService.GetChatMessage` 的 RPC 实参，字段可见 `metadata`, `prompt`, `chatMessagePrompts`, `useInternalChatModel`, `internalChatModel`, `customModelInfoOverride`, `requestType`, `configuration`, `experimentConfig`, `tools`, `toolChoice`, `systemPromptCacheOptions`, `chatModelName`, `trajectoryReference`, `promptId`, `providerSource`, `language`, `enableAiCredits`, `modelName`, `disableParallelToolCalls`, `cascadeId`

**流式文本补全请求骨架：**
- `exa.api_server_pb.GetStreamingModelAPITextCompletionRequest`：`metadata`, `model`, `systemPrompt`, `systemPromptCacheOptions`, `chatMessagePrompts`, `completionConfiguration`, `requestType`, `overrideModelInfo`

**Tab / 补全相关：**
- `TabChatRequest` 当前已能 descriptor 级钉死为 `project = 1`、`request = 2 (*api_server_pb.GetChatMessageRequest)`；对应的 `TabChatResponse` 则是 `response = 1 (*api_server_pb.GetChatMessageResponse)`
- `exa.language_server_pb.GetCompletionsRequest` 另有 `metadata`, `document`, `editorOptions`, `otherDocuments`, `mockResponseData`, `disableCache`, `oracleItems`, `modelName`, `requestedModelId`, `multilineConfig`, `experimentConfig`

**缓存字段的当前收紧：**
- request 侧：`chat_pb.PromptCacheOptions.type = 1`、`chat_pb.CacheControlType = {0=UNSPECIFIED,1=EPHEMERAL}`、`chat_pb.ChatMessagePrompt.promptCacheOptions = 8`、`api_server_pb.GetChatMessageRequest.systemPromptCacheOptions = 13`、`api_server_pb.GetStreamingModelAPITextCompletionRequest.systemPromptCacheOptions = 7`、`language_server_pb.GetCompletionsRequest.disableCache = 8`
- response 侧：`ChatModelMetadata.chatStartMetadata` → `ChatStartMetadata.cacheBreakpoints/systemPromptCache/cacheRequest` → `CacheBreakpointMetadata.contentChecksum`
- `ChatModelMetadata.GetChatStartMetadata` 当前已直接钉到 `+0x80`；`ChatStartMetadata` getter 偏移也已可精确对齐：`createdAt(+0x08)`、`startStepIndex(+0x10)`、`checkpointIndex(+0x14)`、`stepsCoveredByCheckpoint(+0x18)`、`latestStableMessageIndex(+0x30)`、`cacheBreakpoints(+0x38)`、`systemPromptCache(+0x50)`、`timeSinceLastInvocation(+0x58)`、`cacheRequest(+0x60)`、`contextWindowMetadata(+0x68)`
- `CacheBreakpointMetadata` / `CacheRequestOptions` getter 偏移同样已闭环：`index(+0x08)`、`options(+0x10)`、`contentChecksum(+0x18)`；`enabled(+0x08)`、`cacheBreakpointIndices(+0x10)`
- `ContextWindowMetadata` 也已能落地：`estimatedTokensUsed(+0x08)`、`truncationReason(+0x0c)`；结合 struct tag 与 raw bytes 前缀 descriptor 解析，字段号可收紧到 `estimated_tokens_used = 1`、`truncation_reason = 2`，且 `TruncationReason` 精确为 `0=UNSPECIFIED`、`1=PROMPT_CACHE_TTL_EXPIRED`、`2=MAX_TOKEN_LIMIT`
- 继续对现装 `language_server_macos_arm` 做 raw bytes 前缀 descriptor 解析后，这组 schema 已可收紧到：`CacheBreakpointMetadata.index/options/content_checksum = 1/2/3`（其中 `index` 为 `uint32`）、`CacheRequestOptions.enabled/cache_breakpoint_indices = 1/2`（后者为 `repeated uint32`）、`ChatStartMetadata.start_step_index/checkpoint_index/steps_covered_by_checkpoint/created_at/latest_stable_message_index/cache_breakpoints/system_prompt_cache/time_since_last_invocation/cache_request/context_window_metadata = 1/2/3/4/5/6/7/8/9/10`，`ChatModelMetadata.chat_start_metadata = 9`，`TruncationReason = {0,1,2}`
- `GetChatMessageRequest` getter 偏移当前已能精确对应：`metadata(+0x08)`、`prompt(+0x10)`、`chatMessagePrompts(+0x20)`、`useInternalChatModel(+0x38)`、`internalChatModel(+0x3c)`、`customModelInfoOverride(+0x40)`、`requestType(+0x48)`、`configuration(+0x50)`、`experimentConfig(+0x58)`、`tools(+0x60)`、`toolChoice(+0x78)`、`systemPromptCacheOptions(+0x80)`、`chatModelName(+0x88)`、`trajectoryReference(+0x98)`、`promptId(+0xa0)`、`providerSource(+0xb0)`、`language(+0xb4)`、`enableAiCredits(+0xb8)`
- `GetCompletionsRequest` getter 偏移也已可对齐：`metadata(+0x08)`、`document(+0x10)`、`editorOptions(+0x18)`、`otherDocuments(+0x20)`、`mockResponseData(+0x38)`、`disableCache(+0x40)`、`oracleItems(+0x48)`、`modelName(+0x60)`、`requestedModelId(+0x70)`、`multilineConfig(+0x78)`、`experimentConfig(+0x80)`
- descriptor 也把聊天流式响应层本身补实了：`api_server_pb.GetChatMessageResponse` 直接字段是 `message_id(1)`、`delta_text(3)`、`delta_tokens(4)`、`stop_reason(5)`、`delta_tool_calls(6)`、`usage(7)`、`delta_thinking(9)`、`delta_signature(10)`、`thinking_redacted(11)`、`latency(12)`、`citation_metadata(17)`、`delta_raw_generation(18)`、`sherlog_link(19)`、`trace_id(20)`、`stop_message(21)`、`consumed_credits(22)`、`response_model(23)`、`provider_assigned_message_id(24)`；`GetStreamingModelAPITextCompletionResponse` 则只有 `delta_map = 1`
- 这也反向说明：当前 descriptor 下 `ChatModelMetadata/ChatStartMetadata` **不在** `GetChatMessageResponse` 这一层直接出现；它们当前更像挂在 `cortex_pb.CortexStepGeneratorMetadata.chat_model = 1` 下面，再由 `ChatModelMetadata.chat_start_metadata = 9` 承载缓存元数据
- `ChatStartMetadata` 的“最后一跳”也已闭环：`trajectory.proto` 里 `gemini_coder.Trajectory.generator_metadata = 3`（repeated `CortexStepGeneratorMetadata`），`jetski_cortex.proto` 里 `StreamAgentStateUpdatesRequest = { conversation_id=1, subscriber_id=2 }`、`GeneratorMetadatasUpdate.generator_metadatas = 2`、`TrajectoryUpdate.generator_metadatas_update = 2`、`AgentStateUpdate.main_trajectory_update = 7`、`StreamAgentStateUpdatesResponse.update = 1`。因此这组缓存元数据更像 agent-state / trajectory update 流上的 generator metadata，不是 `GetChatMessageResponse` 每帧字段
- service 层还补了一刀：`LanguageServerService.StreamUserTrajectoryReactiveUpdates` 当前 descriptor 直接是 `reactive_component_pb.StreamReactiveUpdatesRequest -> StreamReactiveUpdatesResponse`（server-streaming），其 request 为 `{ protocol_version=1, id=2, subscriber_id=3 }`，response 为 `{ version=1, diff=2 }`。而 `diff` 又是 `MessageDiff -> FieldDiff -> SingularValue/RepeatedDiff/MapDiff` 的通用 patch 容器。换句话说，前端真正订阅到的更像“generic reactive diff stream”，不是直接消费 `jetski_cortex_pb.StreamAgentStateUpdatesResponse` typed 帧
- 这条 generic diff 流的**具体 state 类型**也可继续收紧：`language_server.(*Server).StreamUserTrajectoryReactiveUpdates` (`0x101989310`) 当前可见核心块在加载 `Server+0xe0` 后，和 `implicit.(*UserImplicitTrajectoryManager).StreamReactiveUpdates` (`0x101506500`) 呈现同一条调用骨架；后者又直接落到 `ReactiveComponentServer[*jetski_cortex_pb.ImplicitTrajectory].StreamReactiveUpdates` / `streamReactiveUpdatesImpl`。因此当前最强静态解释是：这条“用户轨迹实时流”在 generic diff 外壳下，实际订阅的是 `ImplicitTrajectory` reactive state，而不是 `CascadeTrajectorySummaries` 或 `CascadeState`
- 这也解释了为什么同一二进制里同时存在三套 typed reactive state：`ReactiveComponentServer[*ImplicitTrajectory]`、`[*CascadeTrajectorySummaries]`、`[*CascadeState]`。它们不是同一回事：当前 `StreamUserTrajectoryReactiveUpdates` 更偏 implicit trajectory 实时态；`GetAllCascadeTrajectories` / `UpdateCascadeTrajectorySummaries` / `ConversationPicker` 更偏 summaries map；而更完整的 cascade 运行态则另有 `CascadeState` 那套 reactive state 家族
- 同时，trajectory 摘要链也已落地：`language_server_pb.GetAllCascadeTrajectoriesResponse.trajectory_summaries = map<string, jetski_cortex_pb.CascadeTrajectorySummary>`；`extension_server_pb.UpdateCascadeTrajectorySummariesRequest.summaries = 1`；`ConversationPickerRequest = { summaries=1, current_cascade_id=2, current_workspace_normalized_path=3, current_workspace_uri=4 }`；`ConversationPickerResponse = { chat_message=1, selected_cascade_id=2, deleted_cascade_ids=3 }`。这说明 conversation picker / 侧边栏摘要更新走的是 summaries map 链，不是整条 trajectory 全量重传
- user trajectory 的显式拉取/调试接口也已落地：`GetUserTrajectoryDebugRequest = { include_all_trajectories=1 }`，`GetUserTrajectoryDebugResponse = { mainline=ImplicitTrajectory, granular=Trajectory, supercomplete=SupercompletePromptTrajectory }`；`GetUserTrajectoryDescriptionsResponse = { trajectories = repeated ImplicitTrajectoryDescription }`；`GetUserTrajectoryRequest = { trajectory_id=1 }` → `GetUserTrajectoryResponse = { trajectory=1(*gemini_coder.Trajectory) }`。这说明前端/IDE 对 user trajectory 至少区分了“implicit 实时态”“granular 全量轨迹”“supercomplete prompt 轨迹”三种视图，不宜再混写成一个统一对象
- `trajectory_id` 的语义也可继续收紧：`GetTrajectoryById` (`0x101507990`) 不是先按 path/scope 查找，而是直接走 saver `Load(id)`；`saveTrajectory` (`0x101507520`) 在 `getTrajectoryType()==1` 这条分支上又把 `UserImplicitTrajectoryWrapper.CascadeID()` 作为 saver key 传入保存链。因此当前更像是：RPC 里的 `trajectory_id` 实际承载的是**持久化 load/save id**，不要再把它宽泛写成“workspace 轨迹 key”
- 与此并行的 `trajectoryKey -> id` 映射链也已补出：`asyncLoadTrajectoryKeyToIdMapFromDisk.func1` (`0x101507730`) 会枚举 saver `ListIDs`，逐条 `Load`，过滤 `getTrajectoryType()==1`，然后用 `implicit.createTrajectoryKeyFromScope` (`0x10150e080`) 生成 scope key，再写回 `manager+0x78` 那张 map；`GetUserTrajectoryKeyToIdMap` (`0x101506330`) 则只是把这张 map 拷贝出来。`Server.GetUserTrajectoryDescriptions` 先调 `GetUserTrajectoryKeyToIdMap` 再调 `GetActiveTrajectoriesByWorkspace`，但这里已可确认：它不是简单把 map value 直接塞进 response
- 更精确地说，`GetUserTrajectoryDescriptions` (`0x101988ec0`) 在 `mapaccess2_faststr` 命中 active wrapper 后，会调用 `UserImplicitTrajectoryWrapper.TrajectoryID()` (`0x10150c030`) 写 `ImplicitTrajectoryDescription.trajectory_id`，再调用 `UserImplicitTrajectoryWrapper.CascadeID()` (`0x10150c1a0`) 与 key->id map value 做 `memequal`，把比较结果写入 `current`。因此这里已经能明确区分：`description.trajectory_id = 内部 trajectory_id`，而 key->id map value 更接近 `cascade_id / persisted saver id`
- `StreamReactiveUpdatesRequest.id` 这口子也可继续收紧：`traj.(*Trajectory).ToProto` (`0x101504040`) 会把 `[traj+0x20]` 作为 `pprof.Labels("trajectory_id", value)` 的 value，其中 key 对应的 rodata `0x10200d7c8` 直接可见字面量 `trajectory_id`；而 `UserImplicitTrajectoryWrapper.initReactiveState` (`0x101509870`) 创建 `ReactiveComponentServer[*ImplicitTrajectory].NewReactiveState` 时，喂进去的正是同一段 `[traj+0x20]`。因此实时订阅 ID 当前最像 wrapped `traj.Trajectory` 的内部 `trajectory_id`，而不像 `createTrajectoryKeyFromScope` 那条 scope key
- 两条 ID 的**生成点**也已补出：`traj.NewTrajectory` (`0x101503990`) 会连续调用两次 `googleuuid/uuid.NewRandom` 并各自 `encodeHex -> slicebytetostring`。后续字段搬运表明：第一段 UUID 进入 `ToProto` 标成 `trajectory_id` 的那组字段；第二段 UUID 则通过 `UserImplicitTrajectoryWrapper.CascadeID()` (`0x10150c1a0`) 进入 `saveTrajectory` 的 saver key。换句话说，reactive 流里的 `id` 与保存链里的 key 从构造阶段开始就是两条并行 ID，不是后面才分叉
- `GetUserTrajectory` 的 request/response 两端也已补出一条更完整的闭环：`saveTrajectory` (`0x101507520`) 在 `getTrajectoryType()==1` 分支里会先取 `UserImplicitTrajectoryWrapper.CascadeID()`，再取 `UserImplicitTrajectoryWrapper.GetTrajectory()`，把 `GetTrajectory()` 的返回值塞进一个持久化 payload 的 `+0x08` 字段，并把同一个 `CascadeID()` 当 saver key 传入保存链；而 `language_server.(*Server).GetUserTrajectory` (`0x101988b40`) 随后经 `GetTrajectoryById -> saver.Load(id)` 取回同类 payload，并直接把 loaded payload 的 `+0x08` 字段拷到 `GetUserTrajectoryResponse.trajectory`。因此当前最强静态解释已经可以写成：**request `trajectory_id` = persisted saver id（≈ `CascadeID()`）**，而 **response `trajectory` = 该 persisted entry 里保存的 `wrapper.GetTrajectory()` proto**
- 结合 `UserImplicitTrajectoryWrapper.GetTrajectory` (`0x10150c320`) 只是取出 wrapper 内部 trajectory 再调用 `traj.(*Trajectory).ToProto` (`0x101504040`)，现在可以进一步收紧：`GetUserTrajectoryResponse.trajectory.trajectory_id` 当前最像 `ToProto` 产物里的**内部 trajectory_id**，不应再与 request 侧 persisted id 混写成同一个值。到这里，`Descriptions.trajectory_id` / reactive `id` / `GetUserTrajectory` request id 三条线已经能静态拆开
- `GetUserTrajectoryDebug` (`0x1019886a0`) 也已补到 response builder 级：入口先走 `UserImplicitTrajectoryManager.GetActiveTrajectoriesByWorkspace`，循环 active wrapper 并逐个调用 `UserImplicitTrajectoryWrapper.GetTrajectory()`，再经 `utils.TruncateTrajectory` 后拼进 `mainline`；随后再走 `SessionRouter.GetCompletionProviderForLatestSession` → `CompletionProvider.GetCurrentGranularTrajectory` / `GetSupercompletePromptTrajectory`，其中 `granular` 与 `supercomplete.trajectory` 也都会经过 `utils.TruncateTrajectory`。因此 debug 视图不是简单“把同一条 trajectory 换个 proto 壳返回”，而是**active implicit wrappers + completion provider 当前态**的混合快照
- 另外，`LanguageServerService.GetCascadeTrajectoryGeneratorMetadata` 这条 typed 拉取链也已钉死：request 是 `{ cascade_id=1, generator_metadata_offset=2, include_messages=3 }`，response 是 `{ generator_metadata=1(*cortex_pb.CortexStepGeneratorMetadata) }`。这说明 `ChatStartMetadata` 并不只能靠内部 `StreamAgentStateUpdatesResponse` 或 reactive diff 间接出现；前端还可以按 offset 直接拉一段 `CortexStepGeneratorMetadata`，再落到 `chat_model -> chat_start_metadata`
- `buildCompletionsRequest` (`0x101843ae0`) 当前更像一个**上游 `language_server_pb.GetCompletionsRequest` → 下游 `codeium_common_pb.CompletionsRequest`** 的转换器：前文已把 `DAT_108bc46a0` 钉到 `codeium_common_pb.CompletionConfiguration.Reset`，`DAT_108c20e20` 钉到 `codeium_common_pb.CompletionsRequest.Reset`
- 同函数里新建的 `codeium_common_pb.CompletionConfiguration` 当前已可对齐到：`numCompletions(+0x08)`、`maxTokens(+0x10)`、`maxNewlines(+0x18)`、`minLogProbability(+0x20)`、`temperature(+0x28)`、`firstTemperature(+0x30)`、`topK(+0x38)`、`topP(+0x40)`、`stopPatterns(+0x48)`、`seed(+0x60)`、`fimEotProbThreshold(+0x68)`；当前窗口还可见 `useFimEotThreshold(+0x70)=1`、`doNotScoreStopTokens(+0x71)=1`、`sqrtLenNormalizedLogProbScore(+0x72)=1`，但**未见** `lastMessageIsPartial(+0x73)` / `returnLogprob(+0x74)` / `disableParallelToolCalls(+0x75)` 的显式写入
- 同函数里生成的下游 `codeium_common_pb.CompletionsRequest` 当前已至少能对齐到：`configuration(+0x08)`、`prompt(+0x10)`、`promptElementRanges(+0x50)`、`promptElementKindInfos(+0x68)`、`promptLatencyMs(+0x80)`、`promptStageLatencies(+0x88)`、`editorLanguage(+0xa8)`、`language(+0xb8)`、`absolutePathUriForTelemetry(+0xc0)`、`relativePathForTelemetry(+0xd0)`、`workspaceUriForTelemetry(+0xe0)`、`experimentFeaturesJson(+0xf0)`、`experimentVariantJson(+0x100)`、`model(+0x110)`、`hasLineSuffix(+0x114)`、`shouldInlineFim(+0x115)`、`repository(+0x118)`、`experimentTags(+0x130)`；另可见 `evalSuffix(+0x138)` 一段字符串写入，但其完整来源仍待继续闭环
- `buildCompletionsRequest` 的已抽块窗口里，当前至少能看到它从上游请求对象读取 `document(+0x10)`、`otherDocuments(+0x20)`、`mockResponseData(+0x38)`、`disableCache(+0x40)`、`modelName(+0x60)` 这些槽位再搬到 scratch，说明 `disableCache` 不是文档猜测，而是 builder 确实在携带的请求位；但值得注意的是，下游 `codeium_common_pb.CompletionsRequest` 当前并**没有**同名 `disableCache` 字段可见，因此更像“builder 消化的控制位”，不是 1:1 直通到最终 payload 的同名字段
- `generator.setCacheBreakpoint` (`0x1013fec50`) 已见明确的 per-prompt 写链：`runtime_newobject(&DAT_108824c20)` → `PromptCacheOptions.type(+0x08)=1` → 挂到目标 `ChatMessagePrompt(+0x60)`；结合枚举，这里的 `1` 现可直接解释为 `CacheControlType.EPHEMERAL`
- `CumulativePromptHandler.SetPersistentCachedContext` (`0x101521f40`) 与 `FetchCachedContextAndRefreshDecision` (`0x101522500`) 也会检查最后一个 `ChatMessagePrompt(+0x60)`；若为空则新建 `PromptCacheOptions`，随后把 `type` 写成 `1`。这说明累计上下文缓存链与 per-prompt `promptCacheOptions` 是直接相连的
- 前文已把 `DAT_1089c13a0` 钉到 `cortex_pb.CacheBreakpointMetadata`；`getSystemPromptCacheMetadata` (`0x1013feeb0`) 会对 system prompt 文本 + prompt 列表做 `proto.Marshal + FNV` 风格校验并返回该对象，因此 `contentChecksum` 现在更应稳稳放在 **response 侧** 缓存元数据，而不是请求必填
- `requestBuilder.buildRequest` (`0x1013fdb90`) 当前已闭环到：先 `setCacheControlForMessages(...)`，再 `getSystemPromptCacheMetadata(...)`，随后把 `cacheBreakpoints` slice 与 `systemPromptCache` 写进一个中间对象；结合 getter 偏移，这里已可进一步收紧为 **直接组装 `ChatStartMetadata`**，而不是仅仅“像 ChatStartMetadata”
- `setCacheControlForMessages` (`0x1013fe7c0`) 现可读成一条明确的“response → next request”桥：若传入 `ChatStartMetadata.cacheRequest.enabled` 为真，则遍历 `cacheRequest.cacheBreakpointIndices`，逐个调用 `setCacheBreakpoint(...)` 生成返回 slice；若无显式 `cacheRequest`，则退回使用 `latestStableMessageIndex(+0x30)` 自动生成断点。这说明 response 侧 `ChatStartMetadata` 会直接影响下一次请求里哪些 prompt 被打上缓存断点
- 但同一窗口里，当前稳定可见的 `ChatStartMetadata` 写入仍只落在 `cacheBreakpoints(+0x38/+0x40/+0x48)` 与 `systemPromptCache(+0x50)`；`timeSinceLastInvocation(+0x58)` / `cacheRequest(+0x60)` / `contextWindowMetadata(+0x68)` 在这条 build path 上暂未见稳定显式赋值
- request 级 `systemPromptCacheOptions` 又缩了一圈：`GetChatMessageRequest.GetSystemPromptCacheOptions` (`0x10090f8a0`) / `GetStreamingModelAPITextCompletionRequest.GetSystemPromptCacheOptions` (`0x100910000`) 当前在整包 recovered xref 里都没有稳定 caller；与此同时，`PromptCacheOptions` runtime type 的直接 xref 仍主要落在 generator / cumulative prompt handler 链，没有扩展到 `GetChatMessageRequest` 近端 constructor
- 但 schema 位置本身现在更硬了：raw descriptor strings 已直接出现 `GetChatMessageRequest -> system_prompt_cache_options -> chat_model_name -> trajectory_reference` 与 `GetStreamingModelAPITextCompletionRequest -> system_prompt/system_prompt_cache_options/chat_message_prompts/completion_configuration/request_type/override_model_info` 两个消息簇；再结合 getter 偏移，可把它们分别记为 `GetChatMessageRequest.system_prompt_cache_options = field 13 / offset +0x80` 与 `GetStreamingModelAPITextCompletionRequest.system_prompt_cache_options = field 7 / offset +0x28`。也就是说，**schema/布局已确认，但行为写链仍未闭环**
- 同一轮 descriptor 还确认了一个容易混淆的分层差异：`api_server_pb.ChatMessageRequestType` 的精确枚举名是 `GENERAL/CONTEXT_CHECK/PLAN/COMMAND/CASCADE/EVAL/ANTIGRAVITY_REVIEW/MQUERY/COMMIT_MESSAGE/CHECKPOINT/FAST_APPLY`（0..11），而外层 `v1internal` 主链当前静态看到的小写 wire 字符串仍是 `chat/context_check/plan/command/agent/eval/mquery/generate_commit_message/checkpoint/fastapply`。因此 `5=CASCADE` 与 wire 上的 `"agent"` 更像同一路径的不同命名层，不宜机械地把内部 enum 名直接当成外层 JSON 字符串。
- `UpdateGetChatMessageRequestWithToolFormatter` (`0x100a5ac90`) 当前可见窗口也只触及 `+0x60..+0x78` 的 tool 相邻区域，仍未见 `+0x80` 写入；因此 request 级 `systemPromptCacheOptions` 目前更像 schema/透传位，不是本地 builder 主动组装的核心字段
- `GetChatMessage` 主函数抽块里当前**未见稳定的 request `+0x80` 直接写入**；唯一明确的请求改写 helper 仍是 `UpdateGetChatMessageRequestWithToolFormatter(...)`，所以 `systemPromptCacheOptions` 更像“schema 已确认、赋值链未闭环”
- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` (`0x1014e2940`) 已直接钉死为 `runtime_newobject(&DAT_108bd93c0)`；而前文已确认 `DAT_108bd93c0 = api_server_pb.GetChatMessageRequest`。继续扫描该 constructor，仍未见 `systemPromptCacheOptions(+0x80)` 写入，也未见对两个 `GetSystemPromptCacheOptions` getter 的调用
- `mquery.SubmitExternalCompletionRequest` (`0x1013b35f0`) 也直接 `newobject(GetChatMessageRequest)`，当前可见写入 `metadata(+0x08)`、`prompt(+0x10)`、`chatMessagePrompts(+0x20)`、`internalChatModel(+0x3c)`、`requestType(+0x48=8)`、`configuration(+0x50)`；descriptor 已把 `api_server_pb.ChatMessageRequestType.8 = MQUERY` 钉死，因此这里的常量 `8` 现在可直接表述为“**descriptor-confirmed 的 MQuery 请求类型**”，同样未见 `+0x80`
- `cortex/handlers.(*IntentHandler).buildChatMessageRequest` (`0x101872120`) 同样直接 `newobject(GetChatMessageRequest)`；继续按 getter 布局扫描写入偏移后，仍只稳定看见 `metadata(+0x08)`、`prompt(+0x10)`、`chatMessagePrompts(+0x20)`、`internalChatModel(+0x3c)`、`configuration(+0x50)` 等前段字段，**没有** `toolChoice(+0x78)` / `systemPromptCacheOptions(+0x80)` / `chatModelName(+0x88)` 的直接写入
- `buildChatMessageRequest` 里还多了一段对 `TrajectoryChatConverter.TrajectoryToChatMessagesToTokenLimitOrStepIndex(...)` 返回消息切片的遍历：会把每个 message-like 中间对象的 `+0x88/+0x90` 清零，然后再继续装配 request 的前段字段；同时还能看到它使用 `tokenizer.GetDefaultTokenCounter`、`metadata_provider.GetMetadata` 等 helper 构造配置。结合当前 getter/caller 现状，这更像 message cleanup + configuration 组装，而不是对 request 尾段 `chatModelName/trajectoryReference/promptId/providerSource/language/enableAiCredits` 的正向赋值。
- `getChatMessageLocal` (`0x1018452f0`) 又给了一条更硬的负证据：其核心搬运段从源对象 `x26` 只解包 `+0x08..+0x78` 这一段低位槽位，布局上正好覆盖 `metadata/prompt/chatMessagePrompts/useInternalChatModel/internalChatModel/customModelInfoOverride/requestType/configuration/experimentConfig/tools/toolChoice`；当前窗口里**没有**对源对象 `+0x88/+0x98/+0xa0/+0xb0/+0xb4/+0xb8` 的读取。因此至少在 local path 这层 wrapper 里，`chatModelName/trajectoryReference/promptId/providerSource/language/enableAiCredits` 还不是被显式消费的主链字段
- 反过来看 generator 路径：`requestBuilder.buildRequest` 虽然确实会调用 `setCacheControlForMessages` 与 `getSystemPromptCacheMetadata`，但这两路返回值当前落在 builder 中间对象的 `+0x40` / `+0x50` 区域，再继续喂给 message-level prompt 组装；仍未见它们被上升成 `GetChatMessageRequest(+0x80)` 或 `GetStreamingModelAPITextCompletionRequest(+0x28)` 的稳定写入
- `getStreamingTextCompletion-range1` 抽块里观测到的 `+0x60`/`+0x28` 写入仍混杂在 `sendUsageDelta` / channel send / 中间结构搬运附近；在当前 getter 布局已明确的前提下，这些命中更应归为响应或 scratch object 操作，不宜直接上升为“请求侧 promptCacheOptions 已确认写入”
- `api_server_client.(*ApiServerClientV2).GetChatMessage` (`0x101842300`) 当前已能钉死只是路由：`shouldUseChatMessageLocal(...)` 为真则走 `getChatMessageLocal(...)`，否则直接回落 `codeassistclient.(*CodeAssistClient).GetChatMessage(...)`
- `shouldUseChatMessageLocal` (`0x101845170`) 当前看到的是 model-routing / override 判定：必要时会 `proto.Merge` 克隆 override 请求，local 判定与模型信息状态相关，不是 cache 字段判定
- `getChatMessageLocal` (`0x1018452f0`) 当前已闭环到 `bot-%s`、BYOM 保护（`0x146` 无 override 直接报错）、`UnleashWrapper`、`GetToolFormatter` + `UpdateGetChatMessageRequestWithToolFormatter(...)`；仍未见 `systemPromptCacheOptions (+0x80)` 直接写入，也未见 fresh `GetStreamingModelAPITextCompletionRequest` 构造
- `getChatMessageLocal.func1/func1.2/func1.1` 也补全了一层：外层先 `errgroup.Go` 起流桥接，`func1.2` 负责 `Wait()` 并把错误送回 channel，`func1.1` 主要是 `selectgo + time.Since` 的流式读取/转发循环。也就是说 local path 当前更像**复用上游 `GetChatMessageRequest` 做本地流桥接**，而不是先重建一份 `GetStreamingModelAPITextCompletionRequest` 再发送。
- `api_server_go_proto_connect.(*apiServerServiceClient).GetChatMessage` (`0x101540450`) 与 `GetStreamingModelAPITextCompletion` (`0x1015404c0`) 目前都已定点到 `connect.(*Client[...]).CallServerStream(...)` wrapper，这说明“local path 返回流式对象”本身**不能**反推出它一定把请求改写成 `GetStreamingModelAPITextCompletionRequest`
- 还能再补一条轻量负证据：当前对多份 objdump 的直接 `bl 0x101540450 / bl 0x1015404c0` 扫描结果为 **0 命中**。这意味着，在现有已展开的业务窗口里，还看不到谁以**直接 callsite** 方式去调这两个 connect wrapper；因此它们当前更像“可用的通用 client 层包装”，而不是已经在 `GetChatMessage` 主链里显式命中的关键节点。
- 上下文相关请求体也从 descriptor 直接落地：`RecordContextRefreshRequest` 记录 `refresh_reason/did_refresh/current_document_*/latency/code_context_counts/local_codebase_queries/context_module_stats_json/refresh_error`；`RecordPinnedContextRequest` 记录 `scope/previous_scope`；`analytics_pb.RecordContextToPromptRequest` 记录 `prompt_user/chat_message_id/retrieved_code_context_item_metadata/latency_ms/timestamp/cortex_state/prompt_id`。这条链是上下文模块审计，不是 prompt cache schema 的别名
- `analytics_pb.RecordPromptRequest` 也补到 getter 偏移级：`metadata(+0x08)`、`request(+0x10)`、`prompt_id(+0x18)`、`timestamp(+0x28)`、`ip(+0x30)`、`inference_address(+0x40)`、`provider_source(+0x50)`、`api_server_address(+0x58)`、`firstline_model(+0x68)`、`prompt_components(+0x70)`、`is_server_side_prompt(+0x78)`、`unified_prompt_components(+0x80)`、`cortex_trajectory_reference(+0x88)`；而 `prompt_pb.UnifiedPromptComponents` 则是 `context_module_result(+0x08)`、`cortex_trajectory(+0x10)`、`command_intent_info(+0x18)`、`chat_messages(+0x20..+0x38)`、`code_diagnostics(+0x38..+0x50)`、`knowledge_base_groups(+0x50..+0x68)`。配套地，`prompt.UnifiedPromptComponentsToTruncatedPrompts` (`0x1013ed450`) 开头会直接读取 `RecordPromptRequest` 的 `+0x70/+0x78/+0x80/+0x88`，说明 prompt analytics / truncation 逻辑当前确实直接消费 `prompt_components`、`is_server_side_prompt`、`unified_prompt_components`、`cortex_trajectory_reference` 这组字段。
- 但 `generateInputStep` 里的 `runtime_newobject(&DAT_108b31b60)` 现在也可以继续排除为 `RecordPromptRequest`：一方面 `RecordPromptRequest` getter 布局只到 `+0x88`，另一方面 `generateInputStep` 对 `DAT_108b31b60` 一路写到 `+0xd0`，且同一 type addr 的 code xref 还落在 `injectUserMessageStep`、`userInputStepFromRequest`、`createUserResponseStep`、`codeActionIntentToStep`、`KnowledgeGenerationSubagentHandler.Handle`。因此更强的静态解释是：`documentsToCmResult` 的 `ContextModuleResult` 先挂入一类 step 运行时对象（在 `generateInputStep` 窗口里可见写到 `+0x38`），后续再被上层 prompt 流程折叠进 `UnifiedPromptComponents` / `RecordPromptRequest`，而不是在 `generateInputStep` 处直接 new 出最终 analytics request。
- 与上面这条 schema 结论配套，三个 wrapper 的寄存器传参也拆开了：`RefreshContextForAutocomplete` (`0x10151cbd0`) 与 `RefreshContextForCacheWithDocument` (`0x10151cc50`) 都把常量 `1` 塞进 `completionRefreshContextHelper` 的后段 reason 槽，而 `RefreshContextForChatCompletions` (`0x10151cce0`) 则塞 `5`；结合 `ContextRefreshReason = {1=AUTOCOMPLETE,5=CHAT_COMPLETION}`，这里更像 **refresh_reason** 而不是先前宽猜的 `ContextUseCase`。同时 `RefreshContextForCacheWithDocument` 还会强制两个额外 bool flag 为 `true`，并把额外 document 参数透传给 helper，所以“cache with document” 更像 autocomplete refresh 的特例包装，不是新的请求体类别。`completionRefreshContextHelper` (`0x10151bee0`) 的主要可见调用链仍是 `proto.Clone -> document.UntrustedDocumentAndPositionFromProto -> shared.BuildQueriesFromDocument -> model_config.GetModelInfoFromNameWithFallback -> llm.GetActiveDocumentPrompts`；因此当前静态证据更支持：聊天/缓存上下文 request body 的核心输入来自 active document / derived queries / model info / active-document prompt 生成，而不是另一套隐藏的 request 顶层 cache 开关。
- 再把 `RefreshAndGetContextResultForChatCompletion` (`0x10151e810`) 一并拆开后，可以继续把“匿名上下文审计 builder 在这组函数里”的可能性压低：它当前在错误/取消分支外，主线就是先调 `completionRefreshContextHelper(...)`，随后直接调 `GetCurrentContextModuleResultsForChatMessages(...)` 取 chat 用 `ContextModuleResult`；当前窗口未见 `RecordContextRefreshRequest` / `RecordContextToPromptRequest` 的 `runtime_newobject`，也未见 `encoding/json.Marshal` / `protojson.Marshal`。因此至少在 **refresh helper + chat result wrapper** 这一组里，还看不到 `context_module_stats_json` 或 `code_context_counts` 的最终组装。
- 但也补出两个对匿名 builder 很关键的约束：一是 `shared.(*ContextModuleState).GetContextItemCountBySource` (`0x100afa470`) 会在持锁状态下遍历内部 source map，并用 `runtime_mapassign_fast32(...)` 拷出一份**int32-key / 8-byte value** 的计数表，所以它更像“内部 source code -> count”的 state 快照，而不是请求对象本身；二是 `RecordContextRefreshRequest.code_context_counts` 的 protobuf tag 已直接暴露为 `protobuf_key:"bytes,1,opt,name=key" protobuf_val:"varint,2,opt,name=value"`，即 request 级 map 是 **string-key / varint-value**。这说明真正的请求组装点里，至少还要再做一次 **internal int32 source -> protobuf string key** 的转换。补一条约束：`CodeContextSource.String` (`0x10071c790`) 现已明确只是走 `protoimpl.Export_EnumStringOf(...)` 取 enum 的 canonical 文本；当前业务 caller 仅见于 `relevance.(*weightedBagOfWords).maybeSourceWeightScore` 与 `change_event.UpdateCodeContextItemsForProviders.func1` 的错误日志，所以它目前仍只能作为“若复用 `.String()`，key 会是 proto enum 名”的形态证据，而不是 `RecordContextRefreshRequest` 匿名 builder 已命中的直接证明。
- 配套地，`context_module_stats_json` 的候选 schema 也能落到 getter 偏移：`ContextModuleStats` 顶层为 `context_module_state_stats(+0x08)`、`code_context_item_index_stats(+0x10)`、`get_stats_latency_ms(+0x18)`、`context_module_age_s(+0x20)`；其 `ContextModuleStateStats` 为 `cci_per_source_bytes(+0x08)`、`active_document_bytes(+0x10)`、`other_open_documents_bytes(+0x18)`；`CodeContextItemIndexStats` 为 `all_ccis_bytes(+0x08)`、`num_ccis_tracked(+0x10)`、`term_frequency_map_bytes(+0x18)`、`num_terms_tracked(+0x20)`、`file_to_cci_map_bytes(+0x28)`、`num_files_tracked(+0x30)`、`last_modified_bytes(+0x38)`、`hash_map_bytes(+0x40)`。因此即便当前没钉到具体 marshal 点，也已经能把 `context_module_stats_json` 的潜在内容收紧到**上下文状态大小 + index 体量统计**这一组。
- `RecordChatRequest` 又补到 `cortex_trajectory_reference = 14`、`pinned_context = 15`；`RetrievedCodeContextItemMetadata` 为 `context_sources=1/context_type=2/scorer=3/score=4/provider_metadata=5/is_in_pinned_scope=6`，`ContextRefreshReason = {0,1,2,4,5}`、`ContextUseCase` 至少到 `COMMAND_TERMINAL=9`、`CodeContextSource.7 = PINNED_CONTEXT`。这说明服务端 schema 面上确实预留了“送进 prompt 的 pinned scope / pinned context”语义。不过从对象本体继续往下追，`RecordChatRequest.Reset` 现已能把 request type addr 钉到 `0x108b5b300`，但这个 type 的当前 xref 只落在 generated `api_server_pb._ApiServerService_RecordChat_Handler` 解码 `runtime_newobject(...)`；配套 `GetPinnedContext` (`0x100910630`) 也仍只有 data ref，没有业务 caller。因此 `pinned_context = 15` 目前依然只适合写成**服务端可见 schema 字段**，还不能写成“已静态命中客户端 builder”。
- `RecordChatRequestRecordRequest / BatchRecordChatRequestRecordsRequest` 也没有把这条链补上：`RecordChatRequestRecordRequest.Reset` 对应 type addr `0x108ae1e40`，当前 xref 仍为 0；`BatchRecordChatRequestRecordsRequest.Reset` 对应 `0x10881c220`，xref 只落在 generated `ApiServerService_BatchRecordChatRequestRecords_Handler` 的服务端 decode；`GetChatRequest` / `GetChatRecords` 也还都只有 data ref。配套 connect wrapper `apiServerServiceClient.BatchRecordChatRequestRecords` (`0x101541b00`) 反编译后仍只是把 `self+0x1b0` 上预建好的 client 槽位转交给泛型 connect helper，本身不做 request 组装，而且当前没有新的业务侧 direct caller。也就是说，**batch 录制链目前同样只在 schema / handler 层可见**，不能拿来反证 `RecordChatRequest.pinned_context` 已经在客户端主路径里被实际写入。
- `GetCurrentContextModuleResultsForChatMessages` (`0x10151e290`) 还能看到一个明确的 **source allowlist**：函数在栈上写入 7 个原始 `CodeContextSource` 值 `[3,5,4,1,2,7,10]`，再以 `len=7` 的切片形式传给 `relevance.GetSortedCodeContextItems(...)`；结合 `context_scope.proto` descriptor，这组值现已可还原为 `IMPORT / LAST_ACTIVE_DOC / LOCAL_DIRECTORY / OPEN_DOCS / SEARCH_RESULT / PINNED_CONTEXT / COMMIT_GRAPH`。这进一步说明“入 prompt 候选来源”不是开放集合，而是排序前就被固定白名单裁过一轮。
- `relevance.GetSortedCodeContextItems` (`0x1015019b0`) 里现已直接命中 `shared.ReorderCCIsWithPinnedProportion(..., 0.5)`；更关键的是，这个函数后半段会把重排结果当作 **pair 对象** 来处理：`GetSortedCodeContextItems.func1` (`0x1015020e0`) 直接按 `pair[+0x10][+0x38]` 的 float 做排序比较，而主循环最终再把 `pair[+0x08]` 与 `pair[+0x10]` 分别 unzip 成 `sorted_ccis` 与 `retrieval_metadata` 两条并行切片。调用方拿到返回值后又会再校验一次 `len(sorted_ccis) == len(retrieval_metadata)`，然后才进入 `ConstructCciWithSubrangeWithRetrievalMetadata(...)`。因此当前更强的静态解释是：`RetrievedCodeContextItemMetadata` 不是 subrange 阶段临时拼的，而是在排序/重排阶段就已经作为 pair 的第二成员存在。
- Ghidra 反编译把上面这点又钉实了一层：`ConstructCciWithSubrangeWithRetrievalMetadata` (`0x10151afa0`) 一进来先调 `shared.GetCciWithSubrangesFromCcis(...)`，随后主要只是 `runtime_makeslice(&DAT_107f0d160, ...)` + `runtime_newobject(&DAT_1088ea780 = context_module_pb.CciWithSubrangeWithRetrievalMetadata)`，把已有 pair 搬进新的结果切片；当前窗口没有出现 `provider_metadata/scorer/score/is_in_pinned_scope` 的新增写入。因此 `Construct...` 更像 **“保留既有 metadata、给 CCI 补 subrange”**，不是 metadata 真正生成点。
- `shared.(*ContextModuleState).GetCodeContextItemsForSources` (`0x100af9dc0`) 又把字段来源补实了一层：它不是简单“把已有 CCI 原样返回”，而是按 source allowlist 去查 `ContextModuleState` 内部的 `source -> CCI bucket`，先拉平，再按 `shared.GetNodePath(cci)` 去重聚合。首次见到某个 node path 时，会创建 `{cci, metadata}` pair，把 `metadata.context_type` 直接写成 `cci[+0x78]`，`metadata.provider_metadata` 初始化为空 map，并把当前 source enum append 到 `metadata.context_sources`；再次遇到同一路径时，则只继续 append source。另一个值级细节是：`SEARCH_RESULT (=2)` 在这里会拿到 2x 的 per-source budget，其余来源走常规 budget。因此 `context_sources/context_type/provider_metadata(empty map)` 这三个字段在 shared 层就已经具备明确写链。
- 从 `GetCodeContextItemsForSources` 的具体构造窗口看，首次 miss node path 时会直接 `runtime_makemap_small()`，随后 `runtime_newobject(&DAT_108aa7980 = context_module_pb.RetrievedCodeContextItemMetadata)` 会把这颗返回值直接写进 `metadata(+0x40)`；也就是说，`provider_metadata` 当前不是“概念上的空 map”，而是**有明确 `runtime_makemap_small() -> metadata.provider_metadata(+0x40)` 写链**。在同一窗口里仍未看到 `+0x28/+0x30` 的 `scorer`、`+0x38` 的 `score`，也未看到 `+0x48` 的 `is_in_pinned_scope` 写入。这进一步支持：`provider_metadata` 的确是在 shared 层初始化为空，而 scorer/score/pinned bool 要么在后续 scorer 阶段写，要么在当前尚未命中的更上游路径写。更关键的是，这里把 `RetrievedCodeContextItemMetadata.Reset` 的 type addr 也对齐到了 `0x108aa7980`，其当前 alloc xref 除自身 `Reset` 外只稳定落在 **`shared.(*ContextModuleState).GetCodeContextItemsForSources`** 与 **`mquery.parseOpenAIJSON`** 两处：前者负责 shared 层的 `context_type + 空 provider_metadata` 初始化，后者负责 `scorer(+0x28/+0x30) + score(+0x38)` 赋值。再叠加新增的 `mapassign` 模式扫描：在 `context_module / relevance / mquery / completion / language_server` 相关函数里，当前**零命中**“先读 `+0x40` 再调 `runtime_mapassign*`”这类窗口；而 `GetCodeContextItemsForSources` 里靠近 `metadata(+0x40)` 的那次 `runtime_mapassign_faststr` 也只是把 `{cci, metadata}` pair 塞进外层 node-path 聚合 map。到这里为止，更稳的静态结论应升级为：`provider_metadata(+0x40)` 在现有已命名主链里表现为**空 map 初始化、未见后续内容填充**。
- `mquery.parseOpenAIJSON` (`0x1013b3860`) 又把这点钉实了一层：当前可直接看到它从 `GetMQueryResponse.GetScoreBatches(+0x08..+0x18)` 与 `GetMQueryResponse.GetScorerName(+0x20..+0x30)` 读值；随后在 `runtime_newobject(&DAT_108aa7980)` 后，只稳定写 `metadata.score(+0x38) <- ScoreWithStatus.score(+0x0c)`、`metadata.scorer(+0x28/+0x30) <- scorer_name string`。同一窗口里仍**没有**出现对 `metadata.provider_metadata(+0x40)` 或 `metadata.is_in_pinned_scope(+0x48)` 的写入。配套地，对 `GetCodeContextItemsForSources` 做原始反汇编 offset 扫描后，当前也**没有**命中针对 `#0x48` 的显式读写指令。于是当前最稳的分工已经可以写成：**shared 层负责 `context_sources/context_type/empty provider_metadata`，mquery 层负责 `scorer/score`，而 `is_in_pinned_scope` 依旧没有已命名写点。**
- **排序前后两层主链也补成了同样的负证据：** 对 `GetCurrentContextModuleResultsForChatMessages` (`0x10151e290`) 做原始 `#0x48` 扫描，当前**零命中**；对 `GetSortedCodeContextItems` (`0x1015019b0`) 的 `#0x48` 命中也只剩一组 `sp+0x48` 栈槽 spill/reload，不涉及 metadata 对象字段。这意味着在“source allowlist -> sorted pairs -> zip metadata”这条已命名主链上，当前也看不到 `is_in_pinned_scope(+0x48)` 的直接写入。
- `shared.ReorderCCIsWithPinnedProportion` (`0x100afc0f0`) 也不只是“把 pinned 项往前挪”这么简单：它先直接读 `metadata.is_in_pinned_scope` (`+0x48`) 把 pinned pair 抽出来，再在“pinned 子集”和“原始全量序列”之间切换；切换依据不是 item 个数，而是 `pinned_chars / total_chars` 是否超过目标比例。这里的 chars 来自 `GetFormattedSnippetForType(cci, 50, formatType, true)` 的返回长度估计，并且 emitted pair 会用 fast64 map 去重。所以这里的 `0.5` 本质上更像**按 snippet 体量控制的混排比例**，不是“前 50% 条目来自 pinned”。同时，当前在 shared 层只看到 `is_in_pinned_scope` 被读、没看到它被写，说明这个 bool 更像在 scorer / 更上游阶段就已经填好。
- `GetSortedCodeContextItems` 自身对 `score` 的后处理也更清了：scorer interface 先写 metadata，随后函数会对每个 pair 调 `relevance.getActivityMultiplier(...)`；非零时直接把 `metadata.score` (`+0x38`) 乘上这个 multiplier，最后 `sort.Slice` 再按这个最终 score 排序。与之对应，`context_module.(*ContextModule).getBestScorer` (`0x10151e070`) 当前也已能从 rodata 短串上分出至少两类 scorer：输入枚举值 `2/3/6` 走 `tokenizer`，而 `1/7/default` 走 `normalized`。这说明 `score` 不是一次性静态值，而是“scorer 原始分 + activity multiplier 后处理”的结果。
- 原始 `language_server_macos_arm` 的 rodata 也把 `scorer` 字面量彻底落地了：`getBestScorer` 两个构造分支里，`0x101fb41ef` 就是 `tokenizer`，`0x101fca7e0` 就是 `normalized`；但 `relevance.(*Bm25Scorer).SortCodeContextItemsByRelevance` (`0x1015035d0`) 真正写进 `RetrievedCodeContextItemMetadata.scorer(+0x28/+0x30)` 的字符串是 `Bm25Scorer` (`0x101fcb9f6`)，并且同一窗口只额外写了 `metadata.score(+0x38)`，未见对 `metadata.provider_metadata(+0x40)` 或 `metadata.is_in_pinned_scope(+0x48)` 的改写。
- 这也让另外两个字段的静态边界更清了：`provider_metadata` 目前仍只在 `GetCodeContextItemsForSources` 里被初始化为空 map；`ReorderCCIsWithPinnedProportion` 只读取 `is_in_pinned_scope(+0x48)`。我对原始二进制的上下文模块地址段做直扫后，命中的若干 `+0x48` 写点（`completionRefreshContextHelper`、`RefreshContextForIdeAction`、`change_event.(*ActiveDocumentChangeHandler).UpdateContextModuleState`、`change_event.(*CursorPositionChangeHandler).UpdateContextModuleState`）都伴随 `+0x4c/+0x50` 或 handler-state 邻接写入，结构形状不符合 `RetrievedCodeContextItemMetadata`，因此这些点应先排除在外。
- `RecordContextRefresh` / `RecordContextToPrompt` / `RecordPinnedContext` 这三个 generated connect wrapper 也又收紧了一层：Ghidra 直接反编译可见，它们各自只是把 receiver 上预建好的 connect client 字段转交给泛型 helper（`apiServerServiceClient` 上分别是 `+0xa8` / `+0xb0` / `+0xe8`；analytics client 的 `RecordContextToPrompt` 则是 `+0x10`），并未在 wrapper 自身做任何 request 组装。与之配套，前轮抓到的 data refs 也已能定性：`0x1079bb018/0x107a61e30/0x107a61e38/0x107a61ec8` 只是直接指回 wrapper entry 的函数指针槽，`0x10afd5964/0x10afd5b7b/0x10afd5b7c/0x10afd5b83` 也只是单字节 `uleb128 0x70` 级别的 runtime metadata，不像新的业务 caller / sender。因此“wrapper 暂无 direct business caller”这条负证据现在更稳了。
- 当前二进制里能直接看到 `RecordCommandUsage request:` / `RecordCommandUsage error:` 这类 client logging 字面量，但**没有**发现同风格的 `RecordContextToPrompt request:`、`RecordContextRefresh request:`、`RecordPinnedContext request:` 一类请求日志串。这虽然不能单独证明“绝不会发送”，但与前面的 wrapper-xref 结果叠加后，更支持：**`RecordContextToPrompt` 目前没有像 `RecordCommandUsage` 那样暴露在可见 client logging / wrapper 主路径上。**
- 继续用原始二进制 `otool -tvV` 做**全量 direct-call 反查**后，对 `apiServerServiceClient.RecordContextRefresh` (`0x101540ca0`)、`RecordContextToPrompt` (`0x101540d10`)、`RecordPinnedContext` (`0x101541020`) 三个 wrapper 地址做全文检索，命中的仍只有它们各自内部的 trampoline `b` 指令，没有新的 `bl 0x101540ca0/0x101540d10/0x101541020` 业务侧直接调用。也就是说，当前不仅在 Ghidra xref 上没看到 caller，在原始反汇编的直接分支层面也**没有**额外正证据支持“某个命名清晰的上层函数直接调了这三个 wrapper”。
- request 对象本体也可反查到：`RecordContextToPromptRequest.Reset` 可把 type addr 钉到 `0x108ad4600`，`RecordContextRefreshRequest.Reset` 对应 `0x108b84540`，`RecordPinnedContextRequest.Reset` 对应 `0x1089bfca0`。但这三者的当前 type-xref 只落在 generated **服务端 handler** 的 decode `runtime_newobject(...)`——分别是 `analytics_pb._AnalyticsService_RecordContextToPrompt_Handler`、`api_server_pb._ApiServerService_RecordContextToPrompt_Handler`、`api_server_pb._ApiServerService_RecordContextRefresh_Handler`、`api_server_pb._ApiServerService_RecordPinnedContext_Handler`；**没有**落到新的 client/business builder。换句话说，当前不仅 wrapper 没 caller，连这三类 audit request 本体也还没在本二进制主路径里出现一条清晰的“显式 new + 组装 + send”链。
- `shared.(*ContextModuleState).GetContextItemCountBySource` (`0x100afa470`) 也补做了同样的 `otool -tvV` direct-branch 反查：除函数自身尾跳外，当前没有新的 `bl 0x100afa470` 命中。再结合它函数体里已经能稳定看到 `mutex` + `runtime_mapassign_fast32(...)` 复制内部 **int32-key** 计数 map，这更支持它只是 state 侧 counter export，而不是当前已暴露出来的 `RecordContextRefreshRequest.code_context_counts` 最终 builder。
- `completionRefresh` 三个 wrapper 的寄存器准备也更细了：`RefreshContextForAutocomplete` (`0x10151cbd0`) 在跳入 `completionRefreshContextHelper` 前会把 `x10=1`、`x11=0`，并把上游两个参数透传到 `x7/x8`；`RefreshContextForCacheWithDocument` (`0x10151cc50`) 则额外把 `x8=1`、`x9=1`、`x10=1`，并把 document override 透传到 `x11`；`RefreshContextForChatCompletions` (`0x10151cce0`) 当前稳定可见的是 `x10=5`、`x11=0`。这进一步支持“cache with document = autocomplete reason + 额外 flag/document override”的解释，而不是独立 refresh reason。 同时，`RefreshContextForIdeActionRequest` 的 getter 偏移也已落地到 `ide_action(+0xa0)`，而 `RefreshContextForIdeAction` 实际传给 `computeChangeEvents` 的对应位是 `request.ide_action == IDE_ACTION_SAVE`；因此 helper 固定的 `x8=1` 现在更像**复用 SAVE-style 的 position/change-check 位**，不再适合继续当作纯未知布尔。 另外，`checkPositionChange` 当前并不只写 key `1/2`，它还会在 `shared.GetNodePath(...)` 比较后构造 `ContextChangeActiveNode{ active_node, document, actual_node_change }` 并写入 `9(ACTIVE_NODE)`；`checkOpenDocumentsChange` 则继续写 `4(OPEN_DOCUMENTS)`。因此当前高置信度可把这张 map 理解成 **ContextChangeType set**，并把 helper 固定的 `x8=1` 进一步收紧为“至少强制纳入 `CURSOR_POSITION` 相关变化”的 save-style inclusion bit，而不是整张 set 的唯一来源。
- `waitForResultChans` (`0x10151f020`) 的错误路径也更具体了：当前窗口能直接看到 `runtime.convT(...)` 后两次进入公共 formatter (`0x100438200`)，随后才继续走 error interface 包装、`UploadToSentry`、`notifyOfFile`、`GetUniqueUrisFromCodeContextItems`、`computeChangeEvents`、`checkPositionChange`。函数窗口里仍未冒出 `RecordContextRefresh` wrapper、`RecordContextRefreshRequest` 分配，或 `code_context_counts / context_module_stats_json` 组装痕迹，因此它继续更像“刷新结果汇总 + 错误包装 + file notify”，不是匿名审计 sender。raw asm 也说明它入口当前只稳定保存/读取 `x0/x1/x2/x8/x12`，**没有**读 `x9/x10/x11`；而 `RefreshContextForIdeAction.gowrap2` 与 `completionRefreshContextHelper_gowrap1` 传给 `x12` 的 `+0x50` 槽位都能回溯到 `runtime_makechan(..., 1)`。因此 `waitForResultChans` 更像围绕“错误通道切片 + 单格结果通道”做收尾，`x11` 并不是这个 callee 里真正生效的 callback/flag 语义。函数开头那次 `0x100085650` 也能对齐到 `runtime.makemap_small`：它产出的 map 会被当作参数一路传给 `checkPositionChange`/`checkOpenDocumentsChange`。其中 `checkPositionChange` 里已能直接看到 `runtime.mapassign_fast32` / `runtime.mapaccess2_fast32`，并围绕 key `1/2/9` 做写入/查询；配套地，`checkOpenDocumentsChange` 也会对同一类 map 写 key `4`。而 `waitForResultChans` 自身在 join/wrap 完错误后，还会起 `waitForResultChans.func1` 把结果送回那格 `runtime_makechan(...,1)` 的单格 channel，并在 `ContextModule+0x60` 非空且刷新结果里确有 CCI 时走 `GetUniqueUrisFromCodeContextItems(...) -> fs.PathFromURIAndFS(...) -> notifyOfFile(...)` 对每个唯一 URI 做一次本地 file notify。因此这条路径更精确地应理解为**错误汇总 + 单格结果通道 + 基于 CCI URI 的 workspace tracker 通知**，不是匿名审计 sender。进一步看，helper 固定的 `x8=1` 更像“是否强制把 cursor/position 类变化纳入 change-event set”的 SAVE-style 控制位；同一条错误链的另一面也补出了一层：`RefreshContextForIdeAction` / `waitForResultChans` 现在已能稳定看到 `errutil.NewWithDepth`、`withstack_callers(2)`、`UploadToSentry*` 这套本地错误包装与上报序列，但仍**没有**出现 `RecordContextRefreshRequest.refresh_error(+0xa8)` 的显式 request 写入或外发组装。因此现阶段更稳的说法应是：`refresh_error` 的候选值大概率来自这些本地包装后的 error interface，但它在当前二进制里仍未闭环到可见 request builder。
- `change_event` 的两个核心 handler 也已钉到 state update 链：`ActiveDocumentChangeHandler.UpdateContextModuleState` (`0x101517970`) 只接受 `ContextChangeActiveDocument` oneof；取出 payload 后调用 `document.UntrustedDocumentAndPositionFromProto(payload.document)`，成功时在持锁状态下把解出的 active document 写进 context-module state `+0x48`，随后统一进入 `RemoveInvalidCodeContextItemsForProviders -> UpdateCodeContextItemsForProviders`。`CursorPositionChangeHandler.UpdateContextModuleState` (`0x1015190d0`) 则只接受 `ContextChangeCursorPosition`；它同样对 `payload.document` 走 `UntrustedDocumentAndPositionFromProto(...)`，但会把返回三元组写进 state `+0x48/+0x50/+0x58`。因此当前更稳的静态解释是：`ContextChangeCursorPosition` 并不是另一份平铺的 line/column schema，而是仍复用 document proto 内嵌的 position 信息，由 handler 下游一次性还原成“active document + cursor/position wrapper”状态。
- 与之配套，provider refresh helper 也更清楚了：`UpdateCodeContextItemsForProviders` (`0x1015186b0`) 会先建两个 channel（`makechan(...,0)` 与 `makechan(...,1)`），随后对 provider slice 逐个起 `func1/gowrap1`，末尾再起 `func2` 做汇总，所以它更像“并发扇出/扇入的 code-context provider 更新器”，不是审计 request builder。`OpenDocumentChangeHandler.UpdateContextModuleState` (`0x101519700`) 也补出了一层：它会把 `ContextChangeOpenDocuments.other_open_documents` 取成 slice，逐个调用 `CanConsiderDocumentForOpenDoc(..., 1)` 过滤后再更新内部 open-doc 状态；而 `CanConsiderDocumentForOpenDoc` 本身会先做规范化 path/uri 比较，再结合 repository/context-provider 接口、`Path.IsLocalPath` 与 `Path.Stat` 决定是否纳入 open-doc 集合。换句话说，`OPEN_DOCUMENTS` 变化当前更像“规范化 + 可接受性筛选后再写 state”，不是盲目覆盖原始 slice。
- 还补出一条对 completion cache 很关键的旁证：`getCachableContext` (`0x101891400`) 在文档切片非空时会直接 `bl 0x101890fd0 -> completion_provider.refreshAndFetchCcis`，而 `refreshAndFetchCcis` 自身又**直接**调用 `completionRefreshContextHelper(...)`，并在成功后只继续 `Stopwatch.Lap`、`ContextModule.GetRelevantCCIs`、`ConstructCciWithSubrangeWithRetrievalMetadata` 与本地日志输出；当前既没有经过 `RefreshContextForCacheWithDocument` wrapper，也没有出现 `RecordContextRefreshRequest` / `RecordContextToPromptRequest` 的 `runtime_newobject`、`protojson.Marshal`、`encoding/json.Marshal` 或 generated client dispatch。于是“completion cache 主热路径里藏着 context audit sender”的可能性又下降了一层。
- `completionRefreshContextHelper` 自身的 `reason/override` 分流也被钉得更具体了：函数体里当前显式只落两类 `refresh_reason` —— `*(...+0x22c) == 1` 时进入 AUTOCOMPLETE 分支，读取 `*(...+0x230)` 作为 override bundle，只有该指针为 nil 才回退到 `DAT_108c93fa0`，随后继续 `shared.BuildQueriesFromDocument(...)`；`*(...+0x22c) != 5` 则直接报错，因此在当前窗口里真正走通的只剩 `1` 与 `5`。再结合 `refreshAndFetchCcis` 的 direct call 形状（`x7` 来自 `*(arg5+0x58)+0x14` 的 caller-derived byte，`x8/x9=1/1`，`x10=1`，`x11=PTR_DAT_108e0d718`），completion cache 热路径现在更像**带固定 override bundle 的 AUTOCOMPLETE refresh 内联版**，而不是新的 cache-specific reason / sender。继续把旁路统计候选往下压后，`shared.(*ContextModuleState).GetContextItemCountBySource` 当前也只剩 self-jump/data、没有外部业务 caller；`ContextModuleStats.Reset -> type 0x108a31700` 亦仅见 `Reset` 自身参数引用、无新增业务 xref。配合前面的 getter/otool 负证据，这说明 `code_context_counts / context_module_stats_json` 目前更像**schema 已定、候选数据源已知，但 builder 仍未显式出现**。`local_codebase_queries` 这颗字段的上游也能继续收窄：`shared.BuildQueriesFromDocument` 当前 direct caller 只稳定命中 `llm.getActiveDocumentPromptHelper`、`ContextModule.completionRefreshContextHelper`、`ContextModule.RefreshContextForIdeAction`；而 `CodebaseQueryMap.GetAllQueries / GetQueriesForSources` 当前只见自跳/data ref、没有新的业务 caller。进一步地，`CodebaseQueryMap.GetAllQueries` 当前已经可直接看成**聚合后 `sort.Strings` 的 query-text 导出器**，`GetQueriesForSources` 则是按 source 拼接同一元素类型 `&DAT_1083dfd60`；但 `BuildQueriesFromDocument` 的下游 caller 当前又会把返回元素先当作指针项，再解其 `+0x8/+0x10` 文本字段。因此若后续这颗 repeated string 真被写进 `RecordContextRefreshRequest`，当前最值得优先怀疑的来源已经不是 query-map getter，而是 **`BuildQueriesFromDocument` 返回的有序 query 条目切片**。同时，`RefreshContextForIdeAction` 这一条 caller 还补出了一层局部用途：它在拿到 `BuildQueriesFromDocument` 的返回值后，会重新 `growslice/moveSliceNoCap(...,&DAT_1083dfd60)` 组一份同类型切片，再经 `runtime_mapassign_fast64(&DAT_1086f5fe0, state+0x88, 0)` 写回内部 query map，随后直接进入 `computeChangeEvents(...)`；而进入 `computeChangeEvents -> waitForResultChans` 之后，当前可见主体仍是 change-event set、result/error channel、`notifyOfFile`、`UploadToSentry` 与本地日志/错误包装，没有出现 `RecordContextRefreshRequest` 的 `runtime_newobject`、`protojson.Marshal`、`encoding/json.Marshal` 或 generated connect client dispatch。也就是说，这组 query 条目在现有已命名主链里**先回写本地 query state，再走 change-event/wait 链收尾，仍未显式流向审计 request builder**。再补一条结构侧负证据：对 `ContextModuleState.Snapshot`、`documentsToCmResult`、`stateSnapshotToCascadeContext` 的 `#0x88` 定点扫描后，当前只在 `RefreshContextForIdeAction` 本体看到明确的 `ldr x1,[x3,#0x88]` 读 state 槽位；`Snapshot`/`stateSnapshotToCascadeContext` 当前都只命中 `sp+0x88` 栈槽，没有新的 `state+0x88` 直接读点。这说明这张内部 query map 至少在现有已命名的 snapshot / 导出链里**还没有显式被搬运出去**。
- `completionRefreshContextHelper` 自身的 `reason/override` 分流也被钉得更具体了：函数体里当前显式只落两类 `refresh_reason` —— `*(...+0x22c) == 1` 时进入 AUTOCOMPLETE 分支，读取 `*(...+0x230)` 作为 override bundle，只有该指针为 nil 才回退到 `DAT_108c93fa0`，随后继续 `shared.BuildQueriesFromDocument(...)`；`*(...+0x22c) != 5` 则直接报错，因此在当前窗口里真正走通的只剩 `1` 与 `5`。再结合 `refreshAndFetchCcis` 的 direct call 形状（`x7` 来自 `*(arg5+0x58)+0x14` 的 caller-derived byte，`x8/x9=1/1`，`x10=1`，`x11=PTR_DAT_108e0d718`），completion cache 热路径现在更像**带固定 override bundle 的 AUTOCOMPLETE refresh 内联版**，而不是新的 cache-specific reason / sender。继续把旁路统计候选往下压后，`shared.(*ContextModuleState).GetContextItemCountBySource` 当前也只剩 self-jump/data、没有外部业务 caller；`ContextModuleStats.Reset -> type 0x108a31700` 亦仅见 `Reset` 自身参数引用、无新增业务 xref。配合前面的 getter/otool 负证据，这说明 `code_context_counts / context_module_stats_json` 目前更像**schema 已定、候选数据源已知，但 builder 仍未显式出现**。`local_codebase_queries` 这颗字段的上游也能继续收窄：`shared.BuildQueriesFromDocument` 当前 direct caller 只稳定命中 `llm.getActiveDocumentPromptHelper`、`ContextModule.completionRefreshContextHelper`、`ContextModule.RefreshContextForIdeAction`；而 `CodebaseQueryMap.GetAllQueries / GetQueriesForSources` 当前只见自跳/data ref、没有新的业务 caller。进一步地，`CodebaseQueryMap.GetAllQueries` 当前已经可直接看成**聚合后 `sort.Strings` 的 query-text 导出器**，`GetQueriesForSources` 则是按 source 拼接同一元素类型 `&DAT_1083dfd60`；但 `BuildQueriesFromDocument` 的下游 caller 当前又会把返回元素先当作指针项，再解其 `+0x8/+0x10` 文本字段。因此若后续这颗 repeated string 真被写进 `RecordContextRefreshRequest`，当前最值得优先怀疑的来源已经不是 query-map getter，而是 **`BuildQueriesFromDocument` 返回的有序 query 条目切片**。同时，`RefreshContextForIdeAction` 这一条 caller 还补出了一层局部用途：它在拿到 `BuildQueriesFromDocument` 的返回值后，会重新 `growslice/moveSliceNoCap(...,&DAT_1083dfd60)` 组一份同类型切片，再经 `runtime_mapassign_fast64(&DAT_1086f5fe0, state+0x88, 0)` 写回内部 query map，随后直接进入 `computeChangeEvents(...)`；而进入 `computeChangeEvents -> waitForResultChans` 之后，当前可见主体仍是 change-event set、result/error channel、`notifyOfFile`、`UploadToSentry` 与本地日志/错误包装，没有出现 `RecordContextRefreshRequest` 的 `runtime_newobject`、`protojson.Marshal`、`encoding/json.Marshal` 或 generated connect client dispatch。也就是说，这组 query 条目在现有已命名主链里**先回写本地 query state，再走 change-event/wait 链收尾，仍未显式流向审计 request builder**。再补一条新的排除证据：`completionRefreshContextHelper` 内部那颗会先 `proto.Clone(metadata)`、再直接消费 `active_document(+0x10)` 的 request-like 对象，从 getter 偏移上当前**更像 `RefreshContextForIdeActionRequest` 这一前缀族**；而 reason=5 分支里那颗同时承载 non-zero `chat_messages` 与 model-name-like 字符串的对象，则可由 getter offsets **直接排除**为 `chat_pb.GetChatMessageRequest`（其 `chat_messages=+0x10..+0x20`、`active_document=+0x28`、`chat_model_name=+0x88..+0x90`）、`api_server_pb.GetChatMessageRequest`（其 `chat_message_prompts=+0x20..+0x30`、`tools=+0x60..+0x70`、`chat_model_name=+0x88..+0x90`）以及 `eval_pb.InferData`（其 `chat_messages=+0xc8..+0xd8`、`system_prompt=+0xe0..+0xe8`、`+0x60` 一带只是 `tags`）这三类常见消息体。这说明 reason=5 路径当前至少涉及**两颗不同的输入对象**：一颗是 `metadata + active_document` 前缀的 refresh-request-like 对象，另一颗才是 chat/model 相关对象。配套地，`RefreshContextForChatCompletions` wrapper 自身的 raw asm 也只显示它**原样透传 `x0..x9`，仅额外写 `x10=5`、`x11=0` 再跳进 helper**；因此这两颗未命名输入对象都不是 wrapper 临时构造物，而是来自更上游 caller。
- **用二进制函数类型字符串把这条链继续钉实了：** strings 里现在已直接出现 `GetCurrentContextModuleResultsForChatMessages` 的方法值签名 `func(context.Context, []*chat_go_proto.ChatMessage, *shared.ChatContextConfig, *doc_pos_types.DocumentPositionWrapper) (*context_module_go_proto.ContextModuleResult, error)`，以及 `RefreshAndGetContextResultForChatCompletion` 的方法值签名 `func(context.Context, *state.RequestState, []*chat_go_proto.ChatMessage, *shared.ChatContextConfig) (*context_module_go_proto.ContextModuleResult, error)`。这说明前面通过 decompile 推出来的“消息切片 + 配置对象 + 可选 doc-position override”已经不仅是控制流猜测，而是**函数类型层面的直接证据**。
- **strings 还顺手把 closure 捕获形状钉实了：** `RefreshAndGetContextResultForChatCompletion.func1` 对应的闭包类型字符串现在直接是 `struct { F uintptr; X0 chan error; X1 *context_module.ContextModule; X2 context.Context; X3 *state.RequestState; X4 []*chat_go_proto.ChatMessage; X5 *shared.ChatContextConfig }`。因此这条 goroutine/递归支路上的 `X3/X4/X5`，当前已经可以高置信度直接命名成 `RequestState / chat_messages / ChatContextConfig`，不再只是“几个未命名 capture 槽位”。
- **`ChatContextConfig` 的跨链路作用域也补出来了：** strings 中除上述两条 chat refresh 签名外，还直接出现一条更靠 prompt 生成的函数类型：`func(context.Context, *context_module.ContextModule, *state.RequestState, *prompt_go_proto.UnifiedPromptComponents, *shared.ChatContextConfig, int, bool, bool, *memories.MemoryManager) (string, []*chat_go_proto.ChatMessagePrompt, []*codeium_common_go_proto.PromptStageLatency, []*chat_go_proto.ChatToolDefinition, *chat_go_proto.ChatToolChoice, error)`。因此当前更稳的说法应是：`ChatContextConfig` 并不是只服务于 `GetCurrentContextModuleResultsForChatMessages` 的局部配置，而是**会一路传进 prompt 组装 / message-prompt 生成链**。反过来，当前 strings / 符号面上仍未露出 `ChatContextConfig` 自带 getter 或命名方法，这也解释了为什么现阶段只能靠 `+0x58`、`getBestScorer(...)`、`GetActiveDocumentPrompts(...)` 这些消费点来反推字段语义。
- **又把这条 prompt 链的捕获/实参映射钉实了一层：** `BuildPrompt.func1` 的闭包类型字符串当前是 `struct { X0 *DocumentCacheState; X1 context.Context; X2 *context_module.ContextModule; X3 *state.RequestState; X4 *shared.ChatContextConfig; X5 *prompt_go_proto.UnifiedPromptComponents; X6 *prompt.CumulativeContextConfig; X7 *commandPromptCacheClient; X8 *prompt_go_proto.CommandPromptCacheConfig }`。而对应的闭包实装窗口里，第 2 槽是固定 `context.Context` itab，第 6 槽实际从 `puVar17 + 0x468` 取值。因此这条 async build-prompt 支路上，`0x468` 现在可以**直接落成 `*shared.ChatContextConfig` capture**；同一窗口里 `ConstructCumulativePrompt(...)` 的调用也正是把 `*(puVar22 + 0x468)` 作为实参之一传下去。也就是说，`ChatContextConfig` 不仅“理论上出现在签名里”，而且已能在 `BuildPrompt` 的实际调用窗口里看到**被显式捕获并继续传入 prompt 物化阶段**。
- **`BuildPrompt` 主链本体也给这条结论补了控制流正证据：** `commandPromptCacheClient.BuildPrompt` 当前在 `FetchCachedContextAndRefreshDecision(...)` 之后，会继续 `BuildTrajectoryFromContext(...)`，再直接调用 `CumulativePromptHandler.ConstructCumulativePrompt(...)`。结合上面的函数类型字符串，可以把当前最稳的解释写成：那条带 `*shared.ChatContextConfig`、`*prompt_go_proto.UnifiedPromptComponents`、`*memories.MemoryManager` 的 prompt 生成签名，已经不是“孤立存在的函数类型”，而是**确实落在 BuildPrompt -> ConstructCumulativePrompt 这条实际热路径上**。
- **把 `ChatContextConfig` 的顶层字段也补成了正证据：** `BuildPrompt` 当前会直接读取 `*(chatContextConfig + 0x10)`；若该值为 `0`，它传给 `FetchCachedContextAndRefreshDecision(...)` 的第 4/5 参 interface 对就是 `nil`，非 `0` 时才构造并传入非空对象。随后 `ConstructCumulativePrompt(...)` 又把同一颗 `chatContextConfig` 原样透传给 `BuildTrajectoryFromContext(...)`；后者会直接读取 `ChatContextConfig(+0x10)` 与 `ChatContextConfig(+0x20)`，把前者当作整数上限、后者当作 `float64` 比例（为 `0` 时回退 `0.25`）一起喂给 `getIncludableRangeForDocument(...)`。因此当前至少可以把 `ChatContextConfig` 拆成两层：**顶层 `+0x10/+0x20` 更像 document-range 配置，`+0x58` 则更像模型配置包装**；不要把顶层 `+0x10` 和 `+0x58 -> +0x10` 那颗模型侧枚举混成一位。
- **又把这组顶层位的优先级收紧了一层：** `BuildTrajectoryFromContext(...)` 当前会先调 `GetDocumentInclusionMetadataFromTrajectory(...)`，产出一张按文档字符串 key 索引的 inclusion metadata map；只有当前文档在这张 map 里 miss 时，才回退去读 `ChatContextConfig(+0x10/+0x20)`。同时 `GetDocumentInclusionMetadataFromTrajectory(...)` 当前可见会把 trajectory 项里一组 `+0x18/+0x1c` 的 uint 对按文档 key 追加到 map 值 slice 中。因此更稳的说法应改成：`ChatContextConfig(+0x10/+0x20)` 不是每个文档都会硬命中的主值，而更像**trajectory-derived per-document inclusion metadata 的默认回退配置**。
- **`getIncludableRangeForDocument(...)` 本体也补出了更精确的参数语义：** 它对整数 cap 先做 `cap - 0x28` 检查，低于 `40` 会直接返回 sentinel 错误；ratio 零值则回退 `0.25`，随后按行向两侧扩张并返回 `(start_line_like, end_line_like)` 范围。因此顶层 `ChatContextConfig(+0x10)` 当前比“任意整数上限”更接近**included-line budget**，`(+0x20)` 则更接近**range expansion ratio**。
- **又把 `ChatContextConfig` 的一颗关键内嵌字段收紧了一层：** `GetCurrentContextModuleResultsForChatMessages` 当前会直接读取 `*(chatContextConfig + 0x58) + 0x10` 去做 allowlist / scorer 分支；而 `completionRefreshContextHelper` 的 reason=5 路径里，`GetActiveDocumentPrompts` 又是拿 `GetModelInfoFromNameWithFallback(...)` 的返回值作为实参，并在 callee 内部直接命中 `param_5 + 0x0c` 与 `param_5 + 0x28`——这两处形状正好分别贴合 `ModelInfo.is_internal(+0x0c)` 与 `ModelInfo.model_features(+0x28)`。因此当前最稳的高优先候选已不再是泛泛的“model-bearing 对象”，而是：**`shared.ChatContextConfig(+0x58)` 很可能持有一颗 `*codeium_common_pb.ModelInfo`（或等价模型配置包装）**；对应地，`+0x58 -> +0x10` 更像在读 `ModelInfo.model_type` 这类模型侧枚举，而不是 `context_inclusion_type`。
- **`GetActiveDocumentPrompts` 本体也补出了一条更硬的正证据：** 其 `param_5` 当前不仅在形状上像 `*ModelInfo`，而且函数体会直接读取 `*(param_5 + 0x0c)` 与 `*(param_5 + 0x28)`；随后若 `model_features` 非空，还会继续读其中一颗 `+0x0d` 的布尔位参与 prompt 模板分支。结合 `ModelFeatures` getter 偏移表，这颗 `+0x0d` 现在已可**精确命名**为 `RequiresLlama3Tokens`；同组 bool 还可顺次落到 `+0x08=SupportsContextTokens`、`+0x09=RequiresInstructTags`、`+0x0a=RequiresFimContext`、`+0x0b=RequiresContextSnippetPrefix`、`+0x0c=RequiresContextRelevanceTags`、`+0x0e=ZeroShotCapable`、`+0x0f=RequiresAutocompleteAsCommand`、`+0x10=SupportsCursorAwareSupercomplete`。更细一点看，这里当前不是“无条件按 `requires_llama3_tokens` 分支”，而是先看 `ModelInfo.is_internal(+0x0c)`：只有 internal-model 路径才会继续取 `model_features.requires_llama3_tokens(+0x0d)`，并以其**取反值**驱动后续模板字符串/长度选择；非 internal-model 路径则直接落到另一套固定模板。因而 `GetActiveDocumentPrompts` 消费的已经不是“模型名字符串”，而是**完整的模型配置对象及其 feature flags**；其中当前真正参与模板分支的一颗已从“未知位”收紧到 **`requires_llama3_tokens`**。
- 同样地，`CodeContextSource.String` (`0x10071c790`) 也做了原始反汇编直扫：除它自己的尾跳外，实际 direct call 仍只剩 `relevance.(*weightedBagOfWords).maybeSourceWeightScore` (`0x101501640`) 与 `change_event.UpdateCodeContextItemsForProviders.func1` (`0x101518af0`) 内的两个 callsite，没出现新的 `code_context_counts` map builder 命中。换句话说，`CodeContextSource.String -> proto enum canonical name` 这一点现在已是**更强的形态证据**，但它依然没有升级成 `RecordContextRefreshRequest.code_context_counts` 最终组装点的直接 caller 证据。
- 3 个 request type 的 runtime 真值也已补出来：`(*RecordContextToPromptRequest).Reset` 会走 `runtime_wbZero(&DAT_108ad4600, ...)`，`(*RecordContextRefreshRequest).Reset` 走 `runtime_wbZero(&DAT_108b84540, ...)`，`(*RecordPinnedContextRequest).Reset` 走 `runtime_wbZero(&DAT_1089bfca0, ...)`。但对这 3 个 type addr 做 Ghidra xref 后，当前只命中各自的 service handler（`_AnalyticsService_RecordContextToPrompt_Handler`、`_ApiServerService_RecordContextToPrompt_Handler`、`_ApiServerService_RecordContextRefresh_Handler`、`_ApiServerService_RecordPinnedContext_Handler`），**没有额外 client-side constructor 命中**。因此至少在“带显式 type label 的 runtime newobject/wbZero”这一层，`RecordContext*` 的发起点仍未暴露出来。
- `shared.CciWithRetrievalMetadataToCciWIthSubrangeWithRetrievalMetadata` (`0x100af4170`) 与 `shared.GetCciWithRetrievalMetadataFromCciWithSubrangeWithRetrievalMetadatas` (`0x100af4480`) 也补齐了负证据：前者在 `GetCciWithSubrangesFromCcis(...)` 返回后，只是 `runtime_newobject(&DAT_1088ea780 = context_module_pb.CciWithSubrangeWithRetrievalMetadata)`，把原 `CodeContextItemWithRetrievalMetadata` 的 metadata 指针塞到新对象 `+0x10`；后者则 `runtime_newobject(&DAT_1088eaa20 = context_module_pb.CodeContextItemWithRetrievalMetadata)`，把 subrange 版本里的 metadata 指针再拷回普通 pair。两边都没有对 `RetrievedCodeContextItemMetadata` 内部字段做二次写入，因此这条 conversion 链也可以从 `is_in_pinned_scope` 写点候选里排除。
- 再结合做过的 `#0x48` 指令地图，当前在命名较清晰的相关函数里，真正命中 `metadata(+0x48)` 的仍只有 `shared.ReorderCCIsWithPinnedProportion` 两处 `ldrb` 读取；`GetRelevantCCIs` 只碰到栈槽 `sp+0x48`，`RefreshAndGetContextResultForChatCompletion.func1` 读的是闭包/框架对象 `x26+0x48`，而 `completionRefreshContextHelper` 那个 `str w1,[x0,#0x48]` 也仍与 `+0x4c/+0x50` 相邻写入同组状态字段，不符合 `RetrievedCodeContextItemMetadata` 形状。也就是说，`is_in_pinned_scope` 的真实写点现在更像躲在**未命名 helper 或更外围对象**里，而不是当前这组已命名主链函数。
- `ContextModule` 上此前最可疑的 `+0x60` 槽位又被进一步钉死了一层：它对应 `SetFileNotificationSink` (`0x10151be80`)，而唯一直接构造入口 `language_server.setUpContextModule` (`0x1019970e0`) 会把 `setUpContextModule.func1` (`0x101997600`) 封成 closure 写入这里；该 closure 进一步只是在文件通知到来时转调 `workspace_manager.(*WorkspaceInfoManager).StartTrackingPath` (`0x100c89dc0`)。同时，`setUpContextModule` 里保存到 `sp+0x260` 的 `{0x101997690, ...}` 也已可解释为 `runtime/trace.StartRegion(...)` 返回对象的 defer 槽位，而不是另一个可疑注册器。再补一层函数级正证据：`notifyOfFile` (`0x10151f4f0`) 会先判 `ContextModule+0x60` 非空，再把 `notifyOfFile.func1` 封成 closure 丢给 `runtime_newproc`；`notifyOfFile.func1` 只是通过 sink interface 调用 `ContextModule+0x60`，遇错时也只是在 `markers.Is(...)` 不命中特定忽略哨兵时 `UploadToSentry`。再结合 `computeChangeEvents` 与 `waitForResultChans` 里都能直接看到 `PathFromURIAndFS/GetUniqueUrisFromCodeContextItems -> notifyOfFile`，这组函数现在应更精确地归类为**本地 workspace 跟踪 / file notification sink 路径**；它们会异步投递通知并在失败时做本地错误上报，但现阶段不再适合继续当作 `RecordContext*` 直接 caller 的一号嫌疑。
- `ApiServerClient` 的公开 façade 也被再排除了一层：`NewApiServerClient` (`0x10183f200`) 确认同时持有 `api_server` 与 `analytics` 两套 generated client，但当前公开方法里只稳定看到 analytics interface 的 `+0x28/+0x30/+0x40/+0x48` 槽位被调起；`+0x38` 这一槽位（generated `analyticsServiceClient.RecordContextToPrompt`）在 `ApiServerClient` 可见方法窗口里仍未命中。更关键的是，按相同 façade 形状（`ldp [#0x88] -> ldr [slot] -> blr`）做全二进制扫描后，`+0x38` 只命中 `completion_provider.(*CompletionProvider).getRepository` (`0x10189c200`) 这一处 repository 接口调用，并没有落到 `ApiServerClient` / analytics 路径；再结合符号表里也没有 `ApiServerClient.RecordContext*` 公共方法，当前更强的静态结论仍是：`RecordContextToPrompt` 更像**隐藏在别的上层对象/内部字段后的内部调用**，而不是公开 `ApiServerClient` façade 的一部分。包级 slot 统计又把这点钉实了一层：在 `language_server/api_server_client` 包内，按“`ldr [reg,#slot]` 后 3 条指令内 `blr reg`”扫描，当前只看到一个 `slot 0x38` 命中，且唯一落在 `(*ApiServerClient).RecordCortexTrajectory` (`0x101847960`)；继续定点反汇编后可见，这里的 `ldr x1,[sp,#0xe8] -> ldr x1,[x1,#0x38] -> blr x1` 操作的是**传入的接口参数**（同一窗口还连着 `+0x130/+0xa0/+0x138/+0x98/+0x68/+0x108` 一串方法调用），不是 `ApiServerClient` 内部持有的 analytics client 槽位。因此到目前为止，**`api_server_client` 包内仍没有一条可信的 `RecordContextToPrompt` façade / dispatch 命中**。另一条旁证也一致：`google3_devtools_jetski_telemetry_client_telemetryclient.(*AntigravityClient)` 当前可见 record 方法只有 `RecordCommandUsage / RecordCompletions / RecordCortex* / RecordReadURLContent / RecordStateInitializationData / RecordError / RecordObservabilityData` 等，**没有** `RecordContextToPrompt`。因此这条独立 context 审计 RPC 也不宜再回猜到 telemetry client 侧。再往 analytics proto/connect 命名面看，`BatchRecordPrompts` 与 `RecordPromptRequest` 当前也仍只停留在 generated request/response、service handler 与 connect client 层，未出现新的命名业务 façade；这说明**不只是 `RecordContextToPrompt`，连 prompt analytics 这一组 RPC 目前也没有在可见业务层显式暴露出来**。type-xref 又把 prompt analytics 的负证据补硬了一层：`RecordPromptRequest.Reset -> type 0x108b33b40` 当前 **ref_count=0**，而 `BatchRecordPromptsRequest.Reset -> type 0x108834760` 当前只命中 `analytics_pb._AnalyticsService_BatchRecordPrompts_Handler` 与 `api_server_pb._ApiServerService_BatchRecordPrompts_Handler` 两个服务端 decode 入口；因此至少在“显式 request type / runtime newobject”这一层，prompt analytics 也仍未暴露出 client/business builder。
- client 构造链本身也收紧了一层：`NewApiServerClient` (`0x10183f200`) 当前 xref 只落 `language_server.setUpAPIServerClient` (`0x1019946e0`)；而 `NewAnalyticsServiceClient` (`0x1015235e0`) 与 `NewApiServerServiceClient` (`0x101534f40`) 的当前 code xref 又都只回指 `NewApiServerClient`。更细一点看，`NewApiServerClient` 会把 `NewApiServerServiceClient` 返回的 interface pair 直接写进内部 `+0x88/+0xe8`，把 `NewAnalyticsServiceClient` 返回的 pair 写进 `+0xa0/+0xf8`。也就是说，现阶段**没有看到第二条独立的 analytics/api client 工厂链**；若 `RecordContextToPrompt` / `RecordContextRefresh` / `RecordPinnedContext` 还有隐藏 caller，它更像复用启动时注入的这同一组 client 实例，而不是临时再构造一份。
- 与这点相互印证的是，按全符号表再筛一遍后，`RecordContextRefresh` / `RecordContextToPrompt` / `RecordPinnedContext` 在非 proto / 非 connect / 非 handler 命名空间里仍然**零命中**。换句话说，当前二进制确实带着这几条 RPC 的 request / response / generated client 能力，但仍看不到与之对应的命名业务 façade。
- `language_server/api_server_client` 包的**符号面**也整包过了一遍：公开 `(*ApiServerClient)` / `(*ApiServerClientV2)` 方法里可见的 record 类方法只有 `RecordError`、`RecordObservabilityData`、`RecordCompletions`、`RecordCommandUsage`、`RecordTrajectorySegmentAnalytics`、`RecordFullTrajectoryAnalytics`、`RecordTrajectorySegmentEvents`、`RecordCortex*`、`RecordStateInitializationData`、`RecordReadUrlContent`、`RecordAnalyticsEvent` 等，**没有** `RecordContextRefresh` / `RecordPinnedContext` / `RecordContextToPrompt`。同时，对整包符号串再扫一轮后，也没有冒出额外的 `api_server_client.recordContext*` 非导出 helper。换句话说，除了 proto/connect 层的 request / handler / generated client 之外，当前二进制里仍看不到一条命名清晰的业务侧 `RecordContext*` API 面。
- 把 `language_server.setUpAPIServerClient` (`0x101994630`) 里的两个 closure 也解出来了：`setUpAPIServerClient.func1` (`0x101994cb0`) 实际只是 `CodeAssistClient.GetOAuthToken(...)` 的薄包装，`setUpAPIServerClient.func2` (`0x101994c10`) 则调用 `CodeAssistClient.GetUserStatus(...)` 再归并成一个布尔结果；两者随后一起传给 `telemetryclient.NewAntigravityClient(0xabb, func1, func2)`。因此此前可疑的 `1019947ac/1019947e8/10199484c` 一带 closure 装配，当前更应理解为**telemetry client 的 token/status callback**，而不是 `RecordContextRefresh` / `RecordPinnedContext` / `RecordContextToPrompt` 的隐藏 dispatch。
- 配套地，generated `apiServerServiceClient` 的三个上下文审计 RPC 槽位也能直接从 wrapper 读出来：`RecordContextRefresh` (`0x101540ca0`) 取 `self+0xa8` 并走 loop 常量 `1079eb340`，`RecordContextToPrompt` (`0x101540d10`) 取 `self+0xb0` 并走 `1079e86c0`，`RecordPinnedContext` (`0x101541020`) 取 `self+0xe8` 并走 `1079eafc0`。这进一步说明：这些 RPC 确实挂在内部 generated client 字段上，但**当前仍没有公开 `ApiServerClient.RecordContext*` façade**；若有真实业务 caller，更像某个上层 service/manager 直接持有这组 generated client 或其封装对象后以内联方式发起。
- 再把 getter/业务 xref 一起看，`ContextChangePinnedContext.GetPinnedScope/GetMentionedScope`、`RecordPinnedContextRequest.GetScope/GetPreviousScope`、`PersistentContextModuleState.GetPinnedContextScope`、`RetrievedCodeContextItemMetadata.GetIsInPinnedScope` 这些 getter 的当前入口 xref 也都只剩 descriptor/runtime data refs，没落到新的业务 caller。这进一步说明：无论是 `pinned_scope` 赋值，还是 `RecordPinnedContext`/`RecordContextToPrompt` 的真正组装，当前都更像藏在**内联字段访问或未命名 helper** 里，而不是通过显式 getter/wrapper 暴露。
- 再把 getter/业务 xref 一起看，`ContextChangePinnedContext.GetPinnedScope/GetMentionedScope`、`RecordPinnedContextRequest.GetScope/GetPreviousScope`、`PersistentContextModuleState.GetPinnedContextScope`、`RetrievedCodeContextItemMetadata.GetIsInPinnedScope` 这些 getter 的当前入口 xref 也都只剩 descriptor/runtime data refs，没落到新的业务 caller。这进一步说明：无论是 `pinned_scope` 赋值，还是 `RecordPinnedContext`/`RecordContextToPrompt` 的真正组装，当前都更像藏在**内联字段访问或未命名 helper** 里，而不是通过显式 getter/wrapper 暴露。这里又把一个常见误判排掉了：`language_server.(*Server).GetMatchingContextScopeItems` (`0x1019869f0`) 虽然名字里带 `ContextScope`，但当前反编译看到的主体更像独立检索 RPC——`CancelTokenManager.StartRequest -> getOpenFilesUris/getActiveFileUri -> workspace files/dirs -> MatchQueryStringWithPriority(ContextScopeItem)`，并按允许类型/上下文类型走 workspace-file、workspace-directory 与 node-path-map 分支；它没有暴露 `RetrievedCodeContextItemMetadata` 写链。配套地，`shared.WorkspaceRelativePathsFromPathScopeItem` (`0x100afbce0`) 的当前 code xref 也只稳定落在 `chat.pathScopeItemToDisplayString` (`0x100cdd120`)，更像把 path-scope item 格式化成展示字符串，而不是 prompt / audit builder。换句话说，**pinned scope 搜索/展示链与 `is_in_pinned_scope` metadata 主链目前仍应分开描述**。为了排除“并非直接写，而是先取 metadata 指针后再间接写 `+0x48`”这一类隐藏形态，我又在 `context_module / relevance / mquery / completion / language_server` 相关函数里补做了一轮模式扫描；当前对 `ldr/ldur xN,[...,#0x10/#0x18] -> str/strb ..., [xN,#0x48]` 这类窗口是**零命中**。因此到当前为止，更稳的静态结论应升级为：`is_in_pinned_scope(+0x48)` 在现有已命名主链里**只有读链、未见成型写链**。
- 继续把 `context_state` 的“是否会写回”往保存侧追，`proto_saver.DiskSaver[go.shape.*uint8].Save` (`0x10199d780`) 当前的 direct caller 只剩 `language_server.(*Server).CreateReplayWorkspace` 与四个 `DiskSaver[*ImplicitTrajectory/*Trajectory].Save` wrapper；同包已命名实例也只落在 `Trajectory` / `ImplicitTrajectory`，没有 `PersistentContextModuleState` 对应的 `Save/Load/ListIDs/Prune`。再结合 `CreateReplayWorkspace` 窗口里直接可见的 `ReadTrajectoryFromBigQuery -> BranchFromTrajectoryAtIndex -> replayDownloadPath -> DiskSaver.Save`，当前更应把这条保存链解释为 replay/trajectory 导出，而不是 `PersistentContextModuleState` / `context_state` 的 workspace 持久化。
- 另外，把 `#0x38 -> blr` 的 interface slot 调用做成了更宽的全包扫描：除 service handler / connect stream helper 外，和业务最相关的命中主要只剩 `language_server/api_server_client.(*ApiServerClient).RecordCortexTrajectory`、`completion_provider.(*CompletionProvider).getRepository`、若干 browser subagent handler，以及少数 context/index helper；**没有**再冒出新的 chat/context telemetry sender。也就是说，从更广义的 interface dispatch 侧看，`RecordContextToPrompt` 仍未出现一条清晰的业务调用链。
- 结合 `getChatMessageLocal` 链中唯一清晰可见的请求改写仍是 `UpdateGetChatMessageRequestWithToolFormatter(request, formatter, ...)`，当前更强的静态解释是：local path 更像直接复用上游传入的 `api_server_pb.GetChatMessageRequest` 去做流式 `GetChatMessage`；但这条“直接复用”目前仍是基于多处定点结果的推断，不算最终赋值链闭环
- 把 chat / completion 两侧的上下文结果体一起对齐了：`ContextModule.GetCurrentContextModuleResultsForChatMessages` (`0x10151e290`) 在拿到排序后的 CCI/retrieval metadata 后，末尾直接 `runtime_newobject(&DAT_108ad2080 = context_module_pb.ContextModuleResult)`，当前稳定可见的顶层写槽位只有 `retrieved_cci_with_subranges(+0x08..+0x18)`、`active_document(+0x20)`、`local_node_state(+0x30)`；而 completion 侧 `getCachableContext` (`0x101891400`) 末尾 new 的也是同一个 `ContextModuleResult`，但当前可见写槽位是 `retrieved_cci_with_subranges(+0x08..+0x18)`、`active_document(+0x20)`、`open_documents(+0x40..+0x50)`。这说明 completion cache 并没有单独的“缓存上下文 proto”，而是复用 `ContextModuleResult`，只是字段侧重与 chat 不同：chat 偏 **active document + AST 邻域**，completion cache 偏 **active document + open documents**。
- `GetCurrentContextModuleResultsForChatMessages` 的入参语义也压实了一层：其第 8 参当前可以直接落成**可选的 `DocumentPositionWrapper` override**——为 `nil` 时函数会先走 `ContextModuleState.Snapshot()`，再把 snapshot 里的 active-document wrapper 经 `DocumentPositionWrapper.ToProto()` 写进结果 `active_document(+0x20)`；非 `nil` 时则直接对这颗外部传入 wrapper 调 `ToProto()`。这说明 chat 路径当前支持**不改共享 state、只覆盖本次结果体 `active_document`** 的旁路输入。与此同时，第 7 参现在已经可以直接命名成 **`*shared.ChatContextConfig`**；函数开头会要求它非空，并直接读取 `*(chatContextConfig + 0x58) + 0x10` 去做 allowlist/分支判断，随后同一值还继续喂给 `getBestScorer(...)`。因此到这里为止，更稳的说法应是：reason=5 路径传给 `GetCurrentContextModuleResultsForChatMessages` 的不是单一“chat request”，而是**消息切片 + `ChatContextConfig` + 可选 doc-position override** 的组合。

- 这一轮还能顺手排除一个容易误认的候选：虽然 `chat_pb.GetChatMessageRequest` 里也有 `context_inclusion_type`，但 strings 现已直接给出 `ContextInclusionType = { UNSPECIFIED, INCLUDE, EXCLUDE }`，也就是当前只见 **0/1/2** 三档；而 `getBestScorer(...)` 的实际分支值却是 **`2/3/6 -> tokenizer`**、**`1/7/default -> normalized`**。因此 `ChatContextConfig(+0x58)->+0x10` 这颗枚举位当前**不能**直接命名成 `context_inclusion_type`，它更像另一颗上层配置枚举。
- 配套地，`context_module_pb.LocalNodeState` 的 getter 也已落地为 `current_node(+0x08)`、`closest_above_node(+0x10)`、`closest_below_node(+0x18)`。因此 chat 结果里的 `local_node_state` 更像语法树节点邻域，而不是浏览器/终端状态；这与 `GetCurrentContextModuleResultsForChatMessages` 末尾未写 `browser_state_snapshot(+0x70)` / `running_terminal_commands(+0x58..+0x68)` 的负证据一致。
- `ChatMessageReceivedChangeHandler.UpdateContextModuleState` (`0x101518cf0`) 也从“可能携带整段 chat history”收紧成了更窄的形状：入口先校验 change type，失败直接落到 `context change type is not ChatMessageReceived`；随后读取 `chat_messages` slice，并且只取**最后一条**消息。对最后一条消息的 payload，又只接受 intent 那一支；显式错误分支直接对应 `expected last chat message to be of intent type`。真正成功路径只调用 `chat.GetPromptForSingleMessage(..., lastMessage, 1)`，然后把结果写进 state 的 `+0x60/+0x68/+0x70`，再经 `runtime_mapassign_fast64(..., key=1)` 往 `state+0x88` 挂一个单元素条目，最后统一进入 `RemoveInvalidCodeContextItemsForProviders(...) -> UpdateCodeContextItemsForProviders(...)`。再补一层与 `computeChangeEvents` 的对应关系：`computeChangeEvents` 自身只有在 **incoming `chat_messages` slice 非空，且最后一条消息 payload tag 命中 intent (`PTR_DAT_107964b20`)** 时，才会创建 `ContextChangeChatMessageReceived` 并写入 `key=3(CHAT_MESSAGE_RECEIVED)`；创建时打进去的是**当前整段 `chat_messages` slice**，但 handler 真正消费时仍只取最后一条 intent message。因此这里更准确地应写成：**创建侧保留整段 slice，消费侧只认最后一条 intent message**。
- `ActiveNodeChangeHandler.UpdateContextModuleState` (`0x101517bc0`) 的主流程也收紧了：入口先校验 change type，不匹配就报 `context change type is not ActiveNode`；成功后不是直接覆写一个 current node，而是固定按 `RemoveInvalidCodeContextItemsForProviders(...) -> updateActivityHistory(...) -> UpdateCodeContextItemsForProviders(...)` 的顺序执行。也就是说，active-node change 会先修剪失效 CCI，再更新节点/活动历史，最后统一触发 provider refresh。
- 配套地，`ContextChangeActiveNode.actual_node_change` 的类型也已纠偏：Ghidra 直接扫到的 raw descriptor 文本明确是 `actual_node_change ... (\010)`，也就是 **bool**。同时，raw descriptor 还把 `ContextChangeActiveNode.active_node` 的真实类型钉成了 `codeium_common_pb.CodeContextItem`，而 `CodeContextType` 的枚举值也已能直接从二进制 descriptor / JS bundle 对齐为 `0=UNSPECIFIED`、`1=FUNCTION`、`2=CLASS`、`3=IMPORT`、`4=NAIVE_LINECHUNK`、`5=REFERENCE_FUNCTION`、`6=REFERENCE_CLASS`、`7=FILE`、`8=TERMINAL`。另外，`ActiveNodeChangeHandler.UpdateContextModuleState` 里那段 `4/5` 分叉也已**彻底纠正**：从 ARM64 可直接看到，被比较的不是 active-node payload，也不是 `CodeContextItem.context_type`，而是**原始 `ContextChangeEvent` 的 `context_refresh_reason(+0x18)`**；这一点还能被 `(*ContextChangeEvent).GetContextRefreshReason()`（`0x10086e080`，直接 `ldr w0, [x0,#0x18]`）单独印证。分支本体也不是在二选一传 enum，而是在拼一对 Go string：当 `context_refresh_reason == 4` 时，传给 `updateActivityHistory(...)` 的是字符串 **`"visit"`**（ptr=`0x101f6dd2d`, len=`5`）；否则传的是 **`"edit"`**（ptr=`0x101f640c4`, len=`4`）。后续 `updateActivityHistory` 再把这对 string 作为 action label 传给 `ActivityHistoryIndex.Add(...)`，并与固定类别字面量 `"file"` / `"node"` 组合使用。换句话说，之前把这条 `4/5` 分叉往 `CodeContextType` 上靠，是方向看错了；它真正表达的是**基于 refresh reason 选择 `visit` / `edit` 两种 activity label**。结合当前枚举表，现阶段最稳的解释是：`ContextRefreshReason.IDE_ACTION(4)` 走 `visit`，其余 active-node 刷新路径走 `edit`。
- `ActiveNodeChangeHandler.updateActivityHistory` (`0x101517e90`) 现在已经把 `local_node_state` 的来源闭环：函数一开始就 `runtime_newobject(&DAT_1089c41a0)` 构造 `LocalNodeState`，接着对 payload.document 调 `document.UntrustedDocumentAndPositionFromProto(...)`，再调用 `CodeContextItemIndex.RetrieveCodeContextItemsForInUseDocumentConfig(...)` 拉出当前文档配置下的节点/CCI 视图；随后对 `ActivityHistoryIndex` 做 `Prune(3600000000000)`（即 **1 小时**），并且当前已能看清它写 history 的具体形状：先调用 `ActivityHistoryIndex.Add(self, "file", 4, action, len, fileUri, len)`，后续命中节点时再调用 `ActivityHistoryIndex.Add(self, "node", 4, action, len, nodePath, len)`，其中 action 就是上一条里已经钉死的 `"visit"` / `"edit"`。后半段再按当前位置与 node span 的相对关系选择 `current_node / closest_above_node / closest_below_node`，最后把结果写回共享 state `+0x80`。因此前面 chat result 里的 `local_node_state` 现在已经不只是 getter 推测，而是能闭到**active-node change + 文档位置还原 + in-use retrieval + 1 小时 activity history + file/node 两级 visit/edit 记账** 的真实更新链。
- `ChatMessageReceivedChangeHandler.RegisterContextProviders` (`0x10151a140`) 与 `ActiveNodeChangeHandler.RegisterContextProviders` (`0x10151a030`) 也已被压实为纯 slice 追加：函数体只有 `growslice + typedslicecopy + slice header write-back`，没有 provider-specific 的业务分支。因此这两类 handler 能注册哪些 provider，仍然要继续回到更上游的 handler 构造/装配链去钉，不能从这两个 `RegisterContextProviders` 本体里硬猜。
- 把 `ContextModule.NewContextModule` (`0x10151b420`) 的参数语义继续钉死了：`runtime_mapIterStart(0x108227ce0, ...)` 那张被遍历的表，**就是它的第 1 个入参本身**，类型已能对齐到 `map[ContextChangeType][]context_provider.CodeContextItemProviderInterface`。函数自身主要做两件事：先构建 `int32 -> change handler` 的 handlerMap（当前稳定可见的注册顺序是 `1 -> ActiveDocument`、`4 -> OpenDocument`、`2 -> CursorPosition`、`3 -> ChatMessageReceived`，以及**条件成立时**的 `9 -> ActiveNode`；**当前未见 `6(PINNED_CONTEXT)` / `7(PINNED_GUIDELINE)` 注册位**）；再遍历这个**外部传入的 provider-assignment map**，对每个 key 先 `mapaccess2_fast32(handlerMap, key)`，命中后调 interface slot `+0x18`（`RegisterContextProviders(...)`）把对应 slice 注入 handler，未命中才走 `ContextChangeType.String(key)` + `UploadToSentry()`。因此这里不是 `NewContextModule` 自己“生成 provider”，而是**消费上游已组好的 `change-type -> []provider` 配置表**；若上游真的传入 `6/7`，以当前静态可见代码看更像会落到 `no handler registered for %s` 这条 miss 分支。
- 上游配置表也终于闭到具体构造点：`language_server.setUpContextModule` (`0x1019970e0`) 会在栈上直接组出 `map[ContextChangeType][]CodeContextItemProviderInterface`，随后把它作为第 5 个参数传给 `NewContextModuleFromWorkspace(...)`，再由后者把 `param_5..param_14` 原样转交给 `NewContextModule(...)`。当前静态可见的**精确分配组合**只有 3 组：`1(ACTIVE_DOCUMENT) -> [ImportCodeContextItemProvider, LocalDirectoryCodeContextItemProvider]`、`4(OPEN_DOCUMENTS) -> [OpenDocumentCodeContextItemProvider]`、`2(CURSOR_POSITION) -> [LastActiveDocumentContextItemProvider]`。这里不是名称猜测，而是已经从 setUp 函数里写入的 4 个 itable 指针反解到具体实现：`0x1079879c0 -> Import`、`0x1079879f0 -> LocalDirectory`、`0x107987a20 -> OpenDocument`、`0x107987a50 -> LastActiveDocument`；对应 itable 的第一个业务方法槽位分别落在四个 provider 的 `AddValidCodeContextItems(...)`。
- 这也顺带把 `baseChangeEventHandler.RegisterContextProviders` (`0x1015184a0`) 的地位钉实了：它与五个具体 handler 的 `RegisterContextProviders` 一样，函数体都只是 `growslice + typedslicecopy + write-back`。因此具体 handler 之所以“看起来没业务逻辑”，不是 Ghidra 漏掉了，而是它们本来就只是把**传入的** `[]ContextProvider` 追加到 receiver 自己维护的内部 slice。再结合当前命名符号与 decompile，`change_event` 包里稳定可见的 concrete handler 也仍只有 **ActiveDocument / OpenDocument / CursorPosition / ChatMessageReceived / ActiveNode** 五类，未见 `PinnedContextChangeHandler` / `PinnedGuidelineChangeHandler`。而 `setUpContextModule` 当前只往 provider-assignment map 里写了 key `1/4/2` 三项，默认装配路径下 **`ChatMessageReceived(3)` 与 `ActiveNode(9)` 当前未见 provider slice 注入**；更重要的是，schema 虽然有 `ContextChangePinnedContext` / `ContextChangePinnedGuideline`，但它们的 event/payload getter 当前 xref 也都只剩 data refs、没有业务 caller。因此到这一轮为止，`6/7` 更像是**存在于 proto schema 但未接进当前 context-module runtime wiring 的保留/未接通分支**。
- 配套把 `context_provider` 包里的 concrete provider 也钉了一层：当前只稳定见到 4 类实现，且 `GetSource()` 都是 8-byte 直接返回常量——`OpenDocumentCodeContextItemProvider -> 1`、`ImportCodeContextItemProvider -> 3`、`LocalDirectoryCodeContextItemProvider -> 4`、`LastActiveDocumentContextItemProvider -> 5`。这组 `GetSource()` 真值与上面的精确装配组合正好互相咬合：默认上下文模块 wiring 当前覆盖的是 **import/local-directory/open-document/last-active-document** 四类 source，而不是某套更大的隐式 provider 池。
- 进一步看缓存写回链，`DocumentCacheState.RefreshCacheStateSync` (`0x101893240`) 与 `RefreshCacheStateAsync` (`0x101892e20`) 现在都已能闭到相同主链：先 `getCachableContext(...)`，再 `CumulativePromptHandler.SetPersistentCachedContext(...)`，随后调用 `CumulativePromptHandler.SetTrajectoryStartIndexForCachedContext(...)`。区别主要在调度/并发：sync 版直接被 `commandPromptCacheClient.BuildPrompt` 调用；async 版则由 `BuildPrompt.func1` 触发，并在写回前显式 `RWMutex.Lock()`。
- 同一条 cache 写回链也把 `FetchCachedContextAndRefreshDecision(...)` 那颗“可空 interface”收紧了一层：它并不是泛泛的布尔开关，而会继续流进 `SetTrajectoryStartIndexForCachedContext(...)`。后者当前只有在 interface 非空且其方法 `+0x88` 返回非零时，才会继续 `ProcessTrajectoryForCumulativePrompt(...) -> TrajectoryToChatMessagesToTokenLimitOrStepIndex(...)`，最后把结果写回 handler 的 `trajectory_start_index(+0x28)`；否则就把该位清成 `0`。因此当前更稳的解释是：这颗 interface 是**trajectory start-index 选择/裁剪用的可选输入**，只是其 concrete type 仍未最终命名。
- 这颗可空 interface 还能再收紧一层，而且已有跨函数交叉证据：同一组 `&PTR_DAT_107a40640 + runtime_newobject(&DAT_1085393c0)` 组合，当前不仅出现在 `FetchCachedContextAndRefreshDecision/SetTrajectoryStartIndexForCachedContext`，还稳定出现在 `cortex_utils.BranchFromTrajectory(...)` 的返回值消费位，以及 `CascadeManager.loadCommandsFromTrajectory(...)` / `updateStateForLoadedTrajectory(...)` 的入参位。结合这些 caller 名称，当前更稳的解释已经不是泛泛“某个可选输入 interface”，而是：**`PTR_DAT_107a40640` 高置信对应一颗 trajectory-like interface，`DAT_1085393c0` 则是其单指针 concrete holder**；落到当前 cache 主链里，它更像一颗**可选 branch/derived trajectory**，用于决定 `trajectory_start_index(+0x28)` 从哪一段 trajectory 开始裁剪。这里的 concrete type 仍未最终命名，但继续把它写成普通 bool / opaque selector 已经不合适。
- **又补上一条更硬的类型证据：** `trajectory._ptr_protoTrajectory_.Clone` (`0x100966a40`) 当前已可直接看到：先 `proto.Clone(&PTR_DAT_107956aa0, *param_1)`，若返回值的 itab 仍是 `&PTR_DAT_107956aa0`，就把其 data 指针再装进 `runtime_newobject(&DAT_1085393c0)`，最后返回 `(&PTR_DAT_107a40640, holder)` 这一对 interface 值。换句话说，`DAT_1085393c0` 现在已不只是“trajectory-family holder”的弱猜测，而是**高置信度的 `*protoTrajectory`-backed concrete holder**；对应地，`PTR_DAT_107a40640` 也更像这套 trajectory 抽象接口本身。因而当前 cache 主链里那颗可空 interface，已经可以继续收紧为：**一颗可选的、由 `protoTrajectory` 支撑的 branch/derived trajectory 接口值**。
- **`BranchFromTrajectory` / `BranchFromTrajectoryAtIndex` 真体也补出来了：** `cortex_utils.BranchFromTrajectory` (`0x1010bd5f0`) 当前只是一个薄 wrapper：先取 `NumSteps()`，再直接调用 `BranchFromTrajectoryAtIndex(..., num_steps - 1, include_all_like_bool)`。因此当前 cache 主链里那颗可选 branch trajectory，默认不是“从任意中点随便 branch”，而是**从源 trajectory 的尾步（last step）做 branch**。
- **`BranchFromTrajectoryAtIndex` 本体还纠正了一个字段归属：** 前面写成 `step(+0x24) == 1` 的那颗 enum-like 位，当前已经可以直接落成 **`CortexTrajectoryReference.reference_type(+0x24)`**，不是 source trajectory step 本体字段。新证据是：`DAT_108a83360` 现已能通过 `(*CortexTrajectoryReference).Reset` 钉成 `cortex_pb.CortexTrajectoryReference`，而 getter 也已直接补齐为 `trajectory_id(+0x08..+0x10)`、`trajectory_type(+0x18)`、`step_index(+0x1c)`、`step_type(+0x20)`、`reference_type(+0x24)`；同时 raw enum strings 已把这颗枚举收成 **`UNSPECIFIED(0) / PRUNE(1) / FORK(2)`**。因此 `BranchFromTrajectoryAtIndex` 当前更精确的行为应改写为：它先校验 `branch_index >= -1 && branch_index < NumSteps()`，随后从目标 index 开始**逆向扫描 source trajectory 的 steps**；同时在 `include_all_like_bool == 0` 时，会对伴随的 `CortexTrajectoryReference` 做一次 **`reference_type == PRUNE(1)`** 的筛选。函数接着为新 branch 生成 fresh UUID，并继续回填 trajectory / reference / metadata / steps 等字段。这说明这里参与筛选的不是“step 自身类型”，而是**step reference 的引用类型**；整条链仍然是在**先构造一条 branched trajectory，再由后续链路从该 branch 推出 `trajectory_start_index(+0x28)`**。
- **`TrajectoryToChatMessagesToTokenLimitOrStepIndex` 已把 `trajectory_start_index` 的实际消费钉实：** 该函数入口当前直接做 `NumSteps() <= start_index` 的越界检查；随后主循环从 `NumSteps()-1` 开始倒着扫 step，只有当 `current_step_index >= start_index` 时才继续做 `shouldIgnoreStepForConversion(...)` / `shouldIgnoreEphemeralMessageStep(...)` / `StepToChatMessages(...)`。一旦 `current_step_index < start_index`，该轮 reverse scan 就直接收尾。这说明 `trajectory_start_index(+0x28)` 当前不是抽象“偏好”或“提示”，而是**converter 逆向构造 chat message 切片时的硬下界（inclusive lower bound）**：它会把 branch trajectory 上比该 index 更早的 step 整段裁掉。
- **继续把两层 step filter 本体补成硬证据：** `gemini_coder.Step` getter 当前已可直接落成 `type(+0x08)`、`status(+0x0c)`、`step oneof pair(+0x30/+0x38)`；同时 raw enum strings 也已把前两颗 magic number 对上：**`step.type == 0x17 -> CORTEX_STEP_TYPE_VIEW_FILE_OUTLINE`**，**`step.status == 3 -> CORTEX_STEP_STATUS_PENDING`**。因此 `shouldIgnoreStepForConversion(step)` 里的前两颗条件现在都能直接命名：`step == nil` 时忽略；其次若 **`step.type == VIEW_FILE_OUTLINE` 且 `step.status != PENDING`**，也会直接忽略。随后它还会检查 `step.GetCheckpoint()`（即 oneof tag `&PTR_DAT_107964260`）；若 checkpoint payload 存在且 `CortexStepCheckpoint.intent_only(+0x0c)` 为真，同样直接忽略。更进一步，`isInvalidRenderOldestStep(step)` 也已能直接落成：它先对 `Step.WhichStep()` 查一张 `DAT_108eb4f60` 的 fast32 map，只有命中该表的 step-kind，才继续检查 **`step.status != PENDING`**；否则直接返回 false。而 `Step.WhichStep()` 现已把这 3 个命中值对齐成具体 oneof kind：**`0x1e = GetCheckpoint()`、`0x6f = GetConversationHistory()`、`0x70 = GetKnowledgeArtifacts()`**。换句话说，最旧 step 的“invalid render”并不是泛化到所有 step，而是**仅对 checkpoint / conversation_history / knowledge_artifacts 这三类 oldest-step 做 `status != PENDING` 判废**。整条 filter 链因此可以写成：先做 nil/type/checkpoint 过滤，再对 oldest render-sensitive step 做一次 **`status != PENDING`** 的失效判定。
- **`shouldIgnoreEphemeralMessageStep(...)` 与 `stepIsStableForConversion(...)` 也能再收紧：** 前者当前只对 `step.GetEphemeralMessage()`（oneof tag `&PTR_DAT_1079642a0`）生效，并直接检查 `CortexStepEphemeralMessage.content(+0x08..+0x10)` 与 `media(+0x18..)`；两者都为空时返回忽略。后者则已经从“某张静态 whitelist”升级成**单值白名单**：`cortex_utils.init` 当前只往 `DAT_108ebb510/518` 这张表里写入一个状态值 `3`，也就是 **`CORTEX_STEP_STATUS_PENDING`**。因此 `stepIsStableForConversion(...)` 现在更精确的说法是：它会把 **`status == PENDING`** 的 step 直接视作 stable；若不满足这一条，但 `step.GetRunCommand()`（oneof tag `&PTR_DAT_107957820`）存在且 `CortexStepRunCommand.command_id(+0x60..)` 非空，也同样视作 stable。换句话说，当前“稳定可保留”的 step 主要就两类：**pending step** 与 **带 command_id 的 run-command step**。
- **`chatconverters.init` 与 `prompt.init` 也把两张过滤表落成了实体：** 前者会显式构造 `DAT_108eb4f60 = { checkpoint(0x1e), conversation_history(0x6f), knowledge_artifacts(0x70) }`，以及第二张 `DAT_108eb4f68 = { ephemeral_message(0x67), system_message(0x72) }`。后者则会调用 `prompt_prompt_map_init_0()`（`0x1013eae50`）去填 `DAT_108237660`：当前反编译已可见其逐行 `TrimSpace`、跳过空行与 `#` 注释行、再 `mapassign_faststr(...)=1`。同时，这张 string allow-map 的实际条目现在也已可直接收成 9 项：**`CORTEX_STEP_TYPE_CODE_ACTION`、`GIT_COMMIT`、`GREP_SEARCH`、`VIEW_FILE`、`RUN_COMMAND`、`FIND`、`COMMAND_STATUS`、`CLIPBOARD`、`VIEW_FILE_OUTLINE`**。新的 xref/decompile 也说明，`DAT_108eb4f60 / DAT_108eb4f68` 在当前窗口里都只见 `chatconverters.init` 自身读写；运行时 `TrajectoryChatJudgeConverter.StepToJudgeString` 并**不**直接查这两张全局表，而是对 converter 自身持有的 map 做 `runtime_mapaccess2_fast32(&DAT_108227ee0, self+0x08, step.type(+0x08))`，命中时直接调对应 converter，miss 时才回退 `TrajectoryChatConverter.StepToJudgeString`。因此这两张 kind-map 当前更稳地应看成 **init 期分类/注册资产**，不是运行时唯一 dispatch 点。
- **同一轮还补出一组与第二张 kind-map 相邻的 no-op converter 安装表，并把 `ephemeral/system` 运行时格式也钉出来了：** `chatconverters.init` 在写完 `DAT_108eb4f60 / DAT_108eb4f68` 后，会继续构造 10 个 `NewNoOpStringConverterFn` 闭包，并分别绑定到 `WhichStep()` 值 `0x0c/0x14/0x24/0x31/0x32/0x34/0x5d/0x5e/0x66/0x74`。结合 `Step.Get*` 批量映射，这 10 个值当前已可直接落成：**`finish`、`planner_response`、`suggested_responses`、`tool_call_proposal`、`tool_call_choice`、`trajectory_choice`、`task_boundary`、`notify_user`、`knowledge_generation`、`agency_tool_call`**。同时，`ephemeral_message / system_message / conversation_history / knowledge_artifacts` 这 4 类 step 现在也已看到独立 converter 家族：`NewEphemeralMessageStringConverter`、`NewSystemMessageStringConverter`、`NewConversationHistoryStringConverter`、`NewKnowledgeArtifactsStringConverter`。它们的 `ToOutputString` 实装当前可直接收成：**`system_message` 会把消息正文包进 XML tag；`conversation_history` 与 `knowledge_artifacts` 直接回传 payload string；`ephemeral_message` 则在 inline content 之外，还会对一颗 path-like 字段尝试 `os.ReadFile(...)` 并把读出的文件内容拼进输出**。因此 chatconverter 初始化/运行期当前至少存在三类资产：**init 期 kind-map 分类**、**固定 no-op string converter 集合**、以及**运行时按 `step.type` 选择的专用 string converter**。
- **`shouldFilterTrajectoryStep(...)` 的特殊分支也补成了更具体的路径/行段判断：** 在进入那条“special”分支后，函数当前不是泛泛看 step metadata 就返回，而是会继续取 `step.GetViewFile()`（oneof tag `&PTR_DAT_10795a320`），并直接消费 `CortexStepViewFile.absolute_path_uri(+0x08..+0x10)`、`start_line(+0x18)`、`end_line(+0x1c)`，随后对调用方传入的 `path -> [start,end] range-list` map 做 `mapaccess2_faststr`。只要命中同一路径且任一区间与该 `view_file` 行段发生重叠，就返回 `1`。因此这条特殊分支当前更稳地应理解为：**对一部分 special-case step 额外做“view-file path + line-range overlap”过滤**，而不是简单的 type/status 白名单。
- **又把这条特殊分支里剩下的 metadata 位命名掉了，并补到了确切枚举值：** `step.metadata(+0xf8)` 现在已可直接对齐到 `CortexStepMetadata.cortex_request_source`；相邻后段字段则是 `tool_call_output_tokens(+0xfc)`、`source_trajectory_step_info(+0x100)`、`snapshot_metadata(+0x108)`、`internal_metadata(+0x110)`、`wait_for_previous_tools(+0x118)`。更重要的是，`CortexRequestSource` 的 descriptor hex 已经把当前可见值顺序钉实为：**`UNSPECIFIED=0`、`CASCADE=1`、`USER_IMPLICIT=2`**。因此 `shouldFilterTrajectoryStep(...)` 开头那条 `metadata(+0xf8) == 1`，当前不应再宽写成“某条 special request-source 分支”，而应直接写成 **`cortex_request_source == CORTEX_REQUEST_SOURCE_CASCADE(1)`**。
- **再补一组负证据：** 目前已定点看过的多条 `CortexStepMetadata` 构造链——`createErrorStepMetadata`、`generateInputStep`、`cciToStep`、`documentToStep`、`codeActionIntentToStep`、`userInputStepFromRequest`、`injectUserMessageStep`——当前都只稳定写到 `+0x10/+0x38/+0x90/+0x98/+0x100` 这一侧，没有直接把 `cortex_request_source(+0xf8)` 写成非零值。也就是说，这颗 `== 1` 的 special-source 目前**不在这些常见 prompt/input/document step constructor 里显式赋值**；它更可能来自仍未命名的 tool/user hook 注入链，或后续的 metadata patch-up。
- **`cortex_request_source = CASCADE(1)` 的正向写点也补出来了：** `cortex_implicit.(*UserImplicitTrajectoryWrapper).AddOrUpdateCascadeStep` (`0x10150c7f0`) 入口会先读 `step.metadata.source(+0x38)`；若命中 `USER_EXPLICIT(4)` 且 `step.type != 0xe` 则直接返回，否则会对**现有 step 的 metadata 指针**执行 `*(step.metadata + 0xf8) = 1`。结合上面已经钉实的枚举表，这里就是把 **`CortexStepMetadata.cortex_request_source` 后置补写成 `CORTEX_REQUEST_SOURCE_CASCADE(1)`**。这说明 `+0xf8` 的生产侧至少已有一条明确闭环：它确实不是 constructor 初始化，而是**在 cascade trajectory 包装/更新链上对既有 step metadata 做的 patch-up**。
- **再补一个字段级纠偏：** 上面这些常见 step constructor 虽然没显式写 `cortex_request_source(+0xf8)`，但确实在写 **`CortexStepMetadata.source(+0x38)`**。当前最稳的定点结果包括：`createErrorStepMetadata -> source=5`，`documentToStep / userInputStepFromRequest / codeActionIntentToStep -> source=4`，`injectUserMessageStep / injectToolCallStep -> source=6`。因此当前不应再把 `+0x38` 和 `+0xf8` 混成一颗“source”：前者是 **step-level source / CortexStepSource**，后者才是 **request-level source / CortexRequestSource**。继续往 tool/hook 侧补查后，`createUserResponseStep` 与 `PreToolHookConverter.ToolCallToCortexStep` 当前也仍未显式把 `cortex_request_source(+0xf8)` 写成非零值；这进一步支持“消费侧已知存在 `cortex_request_source == CASCADE(1)` 分支，但生产侧尚未在已命名 constructor 里闭环”这一判断。
- **再补上一条更硬的自动筛选负证据：** 我把所有引用 `DAT_108c26aa0 = CortexStepMetadata` 的已命名函数共 **21 个** 做了一轮统一筛选，专门找“同一 `runtime_newobject(&DAT_108c26aa0)` 返回对象后续被直接写到 `+0xf8`”的窗口；结果是 **零命中**。这说明到目前为止，`cortex_request_source(+0xf8)` 至少**不是**在这些已命名 `CortexStepMetadata` constructor 内部做的直写字段初始化；它更像来自后续 patch-up、merge 或另一条未命名 helper 链。
- **还能再给 `CortexStepSource(+0x38)` 从“谨慎归因”推进到确切数值：** `CortexStepSource` 的 descriptor hex 已把当前可见值顺序钉实为：**`UNSPECIFIED=0`、`MODEL=2`、`USER_IMPLICIT=3`、`USER_EXPLICIT=4`、`SYSTEM=5`、`SYSTEM_SDK=6`**。因此现有构造点现在可以直接改写成：`createErrorStepMetadata -> SYSTEM(5)`，`documentToStep / userInputStepFromRequest / codeActionIntentToStep -> USER_EXPLICIT(4)`，`injectUserMessageStep / injectToolCallStep -> SYSTEM_SDK(6)`。又补了两条同类正证据：`mixins.GetConversationalHooks.NewMessageDeliveryHook.func3` 与 `language_server.(*Server).CopyTrajectory` 当前也都明确 `runtime_newobject(&DAT_108c26aa0)` 后执行 **`*(metadata + 0x38) = 5`**，也就是继续写入 `SYSTEM(5)`。同时，`TrajectoryChatJudgeConverter.StepToJudgeString` 开头那张 source 黑名单也已钉成长度为 `1` 的 int32 数组 **`[5]`**；也就是说，它当前只会对 **`step.metadata.source == CORTEX_STEP_SOURCE_SYSTEM(5)`** 做日志后直接返回空输出。
- **再补上一条 `MODEL(2)` 的正向写点：** `gemini_coder_framework_generator.(*InjectedPlannerGenerator).Generate` (`0x1013fac70`) 当前可直接看到 `runtime_newobject(&DAT_108c26aa0)` 后执行 `*(metadata + 0x38) = 2`。结合上面已经钉实的枚举表，这里就是把 **`CortexStepMetadata.source` 写成 `CORTEX_STEP_SOURCE_MODEL(2)`**。因此 `source=2` 不再只是 descriptor 里的枚举项，而已经有了明确的业务写点。
- **也把 `AddOrUpdateCascadeStep` 里的 `step.type != 0xe` 收紧成了一个边界结论：** 重新对 `CortexStepType` descriptor hex 定点后，当前可见枚举值从 `VIEW_CODE_ITEM(0xd)` 直接跳到 `ERROR_MESSAGE(0x11)`，并**没有**公开的 `0xe` 项。因此这条 guard 目前不应被草率命名成某个已知 `CortexStepType`；更稳的表述是：`AddOrUpdateCascadeStep` 当前在 `USER_EXPLICIT(4)` 分支上，专门为一颗**未在当前公开 `CortexStepType` descriptor 中露名的内部/遗留 step-type 值 `0xe`** 保留了继续打 `CASCADE(1)` 标签的例外。
- **再补一条负证据：** 我又做了一轮汇编级窗口扫描，只看所有引用 `DAT_108c26aa0 = CortexStepMetadata` 的函数里 `str w?, [x?, #0x38]` 前后的常量装载。当前已明确看到的**直接常量写**只有 `MODEL(2)`、`USER_EXPLICIT(4)`、`SYSTEM(5)`、`SYSTEM_SDK(6)`；**没有**看到把 `3` 直接写进 `source(+0x38)` 的窗口。也就是说，到目前为止 `CORTEX_STEP_SOURCE_USER_IMPLICIT(3)` 仍**没有**一条同级别的直写闭环，更像来自参数透传、对象拷贝，或另一条尚未命名的 helper 链。
- **还把一个误导性候选排掉了：** `createUserResponseStep` 里虽然也出现过一段“从上游对象读 `+0x38/+0x40/+0x48` 再继续写入”的窗口，但这颗上游对象现在已经能直接对齐到 `Step.GetBrowserSubagent()`（oneof tag `&PTR_DAT_1079578a0`），而 `CortexStepBrowserSubagent` 的 getter 也已补齐为：`media(+0x38..+0x48)`、`result(+0x50..+0x58)`、`task_name(+0x60..+0x68)`、`task_summary(+0x70..+0x78)`、`recording_path(+0x80..+0x88)` 等。因此 `createUserResponseStep` 那段 `+0x38/+0x40/+0x48` 读取，当前更稳地应理解为**在复制 `BrowserSubagent.media` 三元组**，不是在写 `CortexStepMetadata.source(+0x38)`。这也意味着它目前**不再是 `USER_IMPLICIT(3)` 的高优先候选写点**。
- **还补了一条“别把相邻的 `3` 看成 source”的纠偏：** 在 `documentToStep`、`cciToStep`、`codeActionIntentToStep`、`userInputStepFromRequest` 等窗口里，确实经常会在 `source(+0x38)=4` 附近看到 `orr x2,xzr,#0x3` 一类常量。但这些 `3` 当前对应的是**外层 `Step.status(+0x0c) = CORTEX_STEP_STATUS_PENDING(3)`**，不是 `CortexStepMetadata.source = USER_IMPLICIT(3)`。也就是说，现阶段“窗口里有个 3”这件事本身，不能再被当作 `USER_IMPLICIT` 的证据。
- **又补了一条仍值得保留的间接候选：** `sdk.(*PreToolHookConverter).ToolCallToCortexStep` 当前虽然仍**没有**直接的 `source(+0x38)` 写入，但它那次 `config.MergeConfigs(..., metadata)` 的类型参数现在已经能对齐到 `CortexStepMetadata` 本体：`PTR_DAT_1079493b0 -> 107f1ba20`，其中 `qword[6] = 0x108c26aa0`（也就是 `DAT_108c26aa0 = CortexStepMetadata`），而配对的 `107962600` 又直接挂着 `_ptr_CortexStepMetadata_.ProtoReflect`。因此这条链现在更稳的表述是：**`PreToolHookConverter.ToolCallToCortexStep` 不是“无关 config merge”，而是在对 `CortexStepMetadata` 做一次 typed merge**。它仍然没有闭环到 `USER_IMPLICIT(3)`，但已经成为当前少数还值得继续追的**间接 source 赋值候选**。
- **把上面这条 merge 的语义也补到函数级了：** `cortex_config.MergeConfigs_go.shape.ptr_uint8_` 当前并不是自定义按字段赋值，而是标准的 **`proto.Clone(base)` / `proto.Merge(clone, override)`** 骨架：若 base 为空则直接 `proto.Clone(override)`，否则先 clone base，再把 override `proto.Merge(...)` 进 clone。把这一点代回 `PreToolHookConverter.ToolCallToCortexStep`，当前更稳的结论是：这条链**确实可能间接带入 `CortexStepMetadata.source`**，但前提是它传进去的那颗上游 `CortexStepMetadata` override 本身已经带值；换句话说，`USER_IMPLICIT(3)` 若真从这里出来，更像**被 merge 继承**，而不是在 `ToolCallToCortexStep` 局部常量写出来。
- **再补一个控制流边界：** `PreToolHookConverter.ToolCallToCortexStep` 当前并不是无条件走这次 typed metadata merge。现有反编译窗口显示，只有在 `applyPreToolHooks()` 返回后的那颗 **hook-result flag byte (`*(... + 0x5f)`) 为真** 时，函数才会 new 一颗 `CortexStepMetadata` override，并调用 `MergeConfigs(CortexStepMetadata, base_metadata, override_metadata)`。这意味着：如果后续真要在这条链上闭环 `USER_IMPLICIT(3)`，它当前更像**某次 pre-tool hook 结果显式带出的 metadata override/base**，而不是所有 tool-call step 默认都会经过的一条通路。
- **再补一条方向性纠偏：** `CustomizationMixinWrapper.PreInvocationHooks.NewCustomPreHooksMcpHook.func1` 当前实际调用的不是 `callMCPTool<AllowTool,DenyReason,Overwrite>`，而是 **`callMCPTool<InjectSteps []injectedStep>`** 这条包装；命中后主要继续走 `injectSteps(...)`。因此 pre-hook 这条路径在当前窗口里首先暴露的是**注入步骤能力**，不是一个显式的 `allow_tool / overwrite` 决策结构。结合上面的 typed `CortexStepMetadata` merge，更稳的说法是：`USER_IMPLICIT(3)` 若沿 pre-hook 线闭环，当前更像来自**某次 hook 命中后的 metadata 继承/注入副作用**，而不是一颗裸露的 `allow_tool.overwrite.source` 常量。
- **再补一条更细的功能边界：** `injectSteps(...)` 当前只稳定支持两类 injected-step kind：字符串 **`"tool_call"`** 与 **`"user_message"`**。命中前者时要求元素 `slot[2]` 非空并继续走 `injectToolCallStep(...)`；命中后者时要求 `slot[3]` 非空并继续走 `injectUserMessageStep(...)`。若 kind 不是这两类，就直接报 “unrecognized command”；当前窗口里也**没有**看到专门的 metadata/source 覆写字段。因此 pre-hook MCP 这条注入链目前最稳地仍应看作**步骤注入通路**，而不是一条已显式暴露 metadata source 覆写的通路。
- **还能把这条注入链再收紧一步：** 上面两类 injected-step 的落地点当前都已经有稳定 source 结论——`injectToolCallStep -> SYSTEM_SDK(6)`，`injectUserMessageStep -> SYSTEM_SDK(6)`。因此把这条事实和 `injectSteps` 的分发规则合起来看，当前更稳的静态结论应是：**pre-hook MCP 的 injected-step 路径本身只能稳定产出 `CORTEX_STEP_SOURCE_SYSTEM_SDK(6)` 的 step**。也就是说，它现在已经**不能**作为 `USER_IMPLICIT(3)` 的直接解释路径；剩下若还要在 pre-hook 线上闭环 `USER_IMPLICIT(3)`，当前就只剩 typed `CortexStepMetadata` merge 这条间接继承链值得继续追。
- **再补 `applyPreToolHooks()` 返回对象的具体类型：** 它在尾段当前会 `proto.Clone(&PTR_DAT_10795d700, ...)`，而 `PTR_DAT_10795d700` 现在已可通过 `0x1007397a0 = _ptr_ChatToolCall_.ProtoReflect` 对齐到 **`codeium_common_pb.ChatToolCall`**。更关键的是，clone 完成后它只稳定改写 `+0x28/+0x30` 这一对字段；结合前面的 getter/usage，这正是 **`ChatToolCall.arguments_json`**。因此 `applyPreToolHooks()` 这条链在当前窗口里能明确做到的是：**把 allow-tool 返回的 overwrite map 累积后 marshal 成 JSON，再在有变化时 clone 一份 `ChatToolCall` 并覆写 `arguments_json`**。这进一步说明：pre-hook 线当前最直接影响的是 tool-call 参数 JSON，不是 `metadata.source` 的本地常量写。
- **再补 `applyPreToolHooks()` 返回形态的函数级边界：** 结合 `ToolCallToCortexStep` 的 callsite，`applyPreToolHooks()` 当前返回的不是单一对象，而更像一组 **`(modified_tool_call *ChatToolCall, changed bool, err error)`**。现有控制流已经足够支持这个收紧：callsite 会分别取 `uVar8`、`extraout_w1`、`extraout_x2/extraout_x3`；而 callee 尾段只有在 overwrite map 累积后的 JSON 与原 `arguments_json` **确实发生变化** 时，才 clone 一份 `ChatToolCall` 并返回 `changed=1`。若 JSON 未变化，则直接走“保持原值”的返回路径。因此当前更稳的解释应是：**pre-hook allow-tool 路径返回的是“是否生成了改写后的 `modified_tool_call`”这一结果，而不是任意 metadata patch 对象**。
- **又把 pre-hook merge 到底改哪一格补成了 getter 级硬证据：** `CortexStepMetadata.GetToolCall = +0x40`，`GetModifiedToolCall = +0x48`，`GetArgumentsOrder = +0x50..+0x68`。而 `PreToolHookConverter.ToolCallToCortexStep` 在走 typed `MergeConfigs(CortexStepMetadata, base, override)` 前，当前只稳定对新建 override metadata 写 **`+0x48`**，也就是 **`modified_tool_call`**；没有看到对 `source(+0x38)`、`tool_call(+0x40)` 或 `arguments_order(+0x50..)` 的直接写入。把这点和前面的 `applyPreToolHooks() -> ChatToolCall.arguments_json` 结论合起来，当前更稳的说法应是：**pre-hook 线主要是在把“改过参数 JSON 的 ChatToolCall”挂到 `CortexStepMetadata.modified_tool_call` 上，再经 typed merge 继承进结果 step**。这进一步说明它与 `USER_IMPLICIT(3)` 的关系已经明显变弱。
- **再补一条广域负证据：** 我又做了一轮更宽的 source 消费扫描，专找相关包里 `ldr/ldur w?, [x?, #0x38]` 之后紧邻对 `#0x3/#0x4/#0x5/#0x6` 的比较；当前除了前面已经明确掌握的 `AddOrUpdateCascadeStep`、`StepToJudgeString` 这类直接窗口外，**没有**再捞出新的业务级 source 比较点。也就是说，到这一步为止，`CortexStepSource` 在当前二进制里仍主要表现为**构造/记录用 provenance 标签**，而不是被广泛消费的运行时路由开关；这也进一步支持把 `USER_IMPLICIT(3)` 视作“枚举已知、活跃写点未见”的保守表述。
- `commandPromptCacheClient.getDocumentCacheState` (`0x1018917b0`) 也能收紧到状态缓存粒度：它先用 `fs.Path.Uri(...)` 生成 key，在内部 map 上 `mapaccess2/mapassign`；miss 时会新建一份 per-document cache state，并挂上 `chatconverters.NewDefaultTrajectoryChatConverter(...)`。因此 command prompt cache 当前更像**按文档 URI 切分的持久缓存状态**，而不是全局共享的一团临时上下文。
- 顺着 `commandPromptCacheClient.BuildPrompt` (`0x101891ad0`) 往下看，主链现在也能收紧成：`getDocumentCacheState` → `CumulativePromptHandler.FetchCachedContextAndRefreshDecision(...)` → （按决策可选）`DocumentCacheState.RefreshCacheStateSync(...)` → `CumulativePromptHandler.ConstructCumulativePrompt(...)`。其中 `BuildPrompt.func1` (`0x101892d40`) 只是一个很薄的后台 wrapper：先调 `RefreshCacheStateAsync(...)`，再调 `pruneCache(...)`。
- 从 `BuildPrompt` 的局部 flag 流程看，当前最强静态解释是：`FetchCachedContextAndRefreshDecision` 返回的 decision 对象首字节控制“这次是否要做 sync refresh”；而 per-document `DocumentCacheState` 上至少还有两位 one-shot 标志参与调度——`+0x09` 在首次 sync path 时会被置位、再次命中同一路径会走 `UploadToSentryContext(...)` 的异常分支，`+0x08` 则控制后台 `BuildPrompt.func1 -> RefreshCacheStateAsync -> pruneCache` 只启动一次。换句话说，这条 completion/command cache 链不是每次无脑双刷，而是 **先按 decision 决定要不要前台同步刷新，再由文档级 one-shot flag 触发一次后台补热/裁剪**。
- 另外，`BuildPrompt` 在调用 `ConstructCumulativePrompt(...)` 前，会先从 `DocumentCacheState` 取出首字段再传下去；而 `getDocumentCacheState` miss 路径又明确是“两段式 newobject”：先造一份挂着 `NewDefaultTrajectoryChatConverter(...)`、默认 trajectory start index = `-1` 的内部 handler，再把它包进外层文档状态对象存进 map。两处合在一起后，当前最强解释是：**map 里缓存的 per-document state 只是一个外层壳，真正被 `ConstructCumulativePrompt` 消费的是其中持有的 `CumulativePromptHandler`**；前面的 `SetPersistentCachedContext/SetTrajectoryStartIndexForCachedContext` 改的也正是这一份 handler。
- `getChatMessageLocal.func1/func1.1/func1.2` 主要是 `errgroup + channel + stream bridge`；其中反复出现的 `+0x28/+0x60/+0x80` 更像响应/中间结构搬运，不宜直接升格为请求 cache 写入
- 目前 getter 也更支持 `trajectoryReference` 是指针槽位、`providerSource`/`language` 是 int32/enum 槽位；2API 若要补这些字段，不宜默认当作任意字符串序列化
- 因此，之前把 `content_checksum` 当作请求必填字段是过度推断；当前更像响应回传的缓存断点/命中元数据

### 25.5 GetStreamingExternalChatCompletions — BYOM 流式路径

`GetStreamingExternalChatCompletions` (0x1014ea820, 448B) 是 BYOM（Bring Your Own Model）流式请求的入口。

分析确认这是一个**闭包构造器**：
- 主函数收集 15+ 个捕获变量（self、authParams、config、所有请求参数）
- 创建闭包结构体（96+ bytes）
- 调用 `runtime.newproc` 启动异步 goroutine 执行 `func1`
- 返回 (nil, nil)

实际流式逻辑在 `func1` (0x1014ea9e0, 1360B) 中，含 `WithAllowBYOM` 子闭包。

- `getStreamingTextCompletion` 当前会先发送请求，再异步拉起 `range1`；因此 `range1` 里的 UUID 生成已可明确降级为**发送后流式 delta 里的 `ChatToolCall.id` fallback`**，不再属于请求侧 `request_id`。
- `range1` 当前稳定解析的是 `content.Part` 的 `FunctionCall / Text / InlineData` oneof 与 `PartialArg_StringValue`。其中 `FunctionCall.Id/Name` 分别进入 `ChatToolCall.id/name`，`FunctionCall.Id` 为空时才会生成 UUID fallback；`PartialArg_StringValue` 只推进 `arguments_json` 的流式增量，不负责重写 `id/name`。
- `thinking_signature` 主链现在可以直接写成：`aiplatform content.Part.thought_signature -> CompletionDelta.delta_signature -> GetChatMessageResponse.delta_signature`。其中 `range1` 会先按 `Part` oneof 分流 `Text / InlineData / FunctionCall`，再把同一颗 `Part` 的 `thought_signature(+0x20/+0x28/+0x30)` 写入 `CompletionDelta.delta_signature(+0x60/+0x68/+0x70)`；若命中完整 function-call 分支，再额外下沉到 `ChatToolCall.thinking_signature(+0x68/+0x70/+0x78)`。
- `GetChatMessage.func2` 已可明确视为 header side-channel：它只从响应头读取 19-byte 的 `x-goog-sherlog-Link`，并构造一颗仅携带 `sherlog_link(+0xa0/+0xa8)` 的 `GetChatMessageResponse`。这条支路不再和普通 delta、`delta_signature` 或 `provider_assigned_message_id` 混写。
- `provider_assigned_message_id(+0xf8)` 当前要拆成标准 chat 与 tab-model 两条路径。**标准 chat** 这边，`GetChatMessage.func1` 与 `getChatMessageLocal.func1.1` 都只是 `CompletionDelta -> GetChatMessageResponse` adapter，外加 `sendUsageDelta -> DAT_10822bbe0[key=0] = *ModelUsageStats` 的 usage-only 特例；现有 `CompletionDelta` getter 已补到 `GetResponseModel(+0xc0)`，但没有 `GetProviderAssignedMessageId`。因此当前更硬的结论是：**标准 chat remote/local 的主 source 本体最多到 `response_model`，且未见 `+0xf8` 的显式 producer。**
- outer/local 的 closure 面也已收口：`CodeAssistClient.GetChatMessage` 外层当前只起 `func1/func2/func3` 三条子支路；`getChatMessageLocal.func1` 当前只起 `func1.1/func1.2` 两条子支路。因此在现有 outer/local 架构上，标准 chat 当前没有再多一条可疑的 success adapter。
- 再往 transport 入口看，`deserializeStreamResponse` 的 **2xx 成功路径** 当前也只返回 `bufio.Scanner + Header` 包装，不会在这一层分配或解码 `GetChatMessageResponse` / `CompletionDelta` / 其它 protobuf 消息对象；所以标准 chat 这边也不存在“成功流一进来就在底层偷偷写 `+0xf8`”的隐藏 producer。
- **tab-model** 这边，`getChatMessageTabModel.func1` 成功支路会先 `protojson.Unmarshal(v1internal.TabChatResponse)`，再直接 `chansend1(TabChatResponse.response)`，随后才按 `delta_tool_calls` 做 fan-out。因而它虽然同样未见显式 `+0xf8` store，但若服务端 JSON 在 `response` 里带该字段，当前可经完整 `TabChatResponse.response` 被隐式带入；对应 JSON key 继续按 proto 字段名 `provider_assigned_message_id` 的 lowerCamelCase 规则收成 `providerAssignedMessageId`。
- 这条 tab-model 路径里还要再区分两类消息：**第一条**是 `protojson.Unmarshal` 后直接送出的完整 `TabChatResponse.response`；**后续**若 `delta_tool_calls.len > 1`，函数才会为每个 tool call `runtime_newobject(GetChatMessageResponse)` 生成 synthetic fan-out 子帧。当前这些 synthetic 子帧只稳定带一小部分字段：单个 `delta_tool_calls`、`message_id`、`latency`、`trace_id`，最后一帧再补 `delta_text / stop_reason / usage`；同样未见对 `provider_assigned_message_id(+0xf8)` 的显式写入。因此 tab-model 上这颗字段的剩余可能性，当前应只保留在**第一条完整 `response`** 上，而不是后续 fan-out 子帧。
- 进一步说，这条**第一条完整 `response`** 的字段面应按 `api_server_pb.GetChatMessageResponse` 的完整 descriptor 来理解，而不是按后续 fan-out 子帧的窄字段子集来推断。也就是说，`provider_assigned_message_id(24)` 在 tab-model 上当前若存在，最稳的承载位就是这颗未裁剪的完整 `response`。
- 更下游的 `apiServerModelAPI.Generate / apiServerModelResponseStream.Msg` 已应整体降级为 **`LanguageServerService.GetModelResponse` 独立 endpoint** 的旁支：`Msg` target 是更小的中间对象 `DAT_108b84ba0`，不是最终 `DAT_108bd9620 = GetChatMessageResponse`；`Generate` 返回的 `PTR_DAT_10798fd38` 已对齐到 `apiServerModelResponseStream.Close / Err / Msg / Receive`；上游 caller 也稳定落在 `Server.GetModelResponse`。因此这条线目前只算“旁证存在一颗 `GetChatMessageResponse`-兼容 source message”，不再并入 `GetChatMessage` 主链的 `provider_assigned_message_id` producer。
- `connect.ServerStreamForClient<GetChatMessageResponse>.Msg/Receive` 这层 generic decode 也应只放在上面的独立 endpoint 语境里理解：它确实可以 lazy allocate 完整 `GetChatMessageResponse`，但当前仍未与 `GetChatMessage` 主链闭环到同一路上。
- `GetChatMessageResponse.GetProviderAssignedMessageId` getter (`0x10090fdb0`) 当前仍只有 1 条 data ref；直接扫 `GetChatMessage.func1` / `func2` / `getChatMessageLocal.func1.1` / `getChatMessageTabModel.func1` 的原始反汇编窗口，也仍只见 `+0xe8` / `+0xf0` 之前的写入，没有对 `+0xf8` 的显式 store。再往下游看，`deserializeStreamResponse` 错误路径只处理 `x-goog-sherlog-Link` / `x-cloudaicompanion-trace-id`，成功路径只返回 scanner/header wrapper，也不负责把 payload 映射到 `+0xf8`。因此当前最稳的收口就是：**标准 chat（remote + local）未命中显式 producer；tab-model 只保留 `TabChatResponse.response` 的 generic protojson 透传可能。**
- `request_id` 主链在静态上仍可看到两段/四段/`image_gen/...` 这些 builder 形态；但 **2026-03-12 live 已明确当前前缀 = requestType**。
- 因此下面关于标准 chat `<normalized(model_string)>/...` 的描述只保留为**静态 builder/internal 线索**，不能再当作当前 canonical live 行为。
- **标准 chat** 的静态四段候选是 `<normalized(model_string)>/<epoch_ms>/<trajectory_reference.trajectory_id>/<trajectory_reference.step_index>`。首段来自 request 对象 `+0x30/+0x38`，对经 `BuildGenerateContentRequest` 进入的路径，优先取 `chat_model_name`，为空时回退 `model_name`，再按 `DAT_108eb3ed0` 可选归一化。
- **BYOM** 与 **video summarization** 都走 `StreamGenerateContent(x4=nil)` 分支，因此不参与四段 `request_id` 第 3 / 第 4 分量解释；两者的首段同样是 `<normalized(model_string)>`。其中 video 路径里的 `video_summarization` 位于另一颗 request 字段，不是 `request_id` 首段；fallback model key `0xf6 = MODEL_GOOGLE_GEMINI_2_5_PRO`。
- **image generation** 继续单列：它确实也构造四段 `image_gen/...`，但这是 `GetImageGeneration` 内部自建的专用 builder，不属于 `StreamGenerateContent` 的 direct caller 面。
- caller 面现在也已经封口：`getStreamingTextCompletion` 当前 direct business caller 只稳定命中 `GetChatMessage.func3` 与 `GetStreamingExternalChatCompletions.func1.4`；而 `StreamGenerateContent` 当前 direct code ref 只稳定命中 `getStreamingTextCompletion` 与 `GetVideoSummarization`。因此在当前可见的文本流式入口里，明确进入非 nil 四段分支的只剩**标准 chat**。
- `GetChatMessage.func3` 的输入对象现在已可直接实名为 `*api_server_pb.GetChatMessageRequest`；标准 chat 进入 `getStreamingTextCompletion/range1` 的上游条件也已收成：**非 tab-model + 未命中前置错误支路**。
- request 侧 `Part` builder 继续保留一条负证据：`newPartFromFunctionCall` 只构造 `Part.FunctionCall` oneof，当前未见回填 `thought_signature`；因此 `thinking_signature` 仍主要是 response / `range1` 侧证据。
- `GetStreamingExternalChatCompletions -> func1 -> func1.4` 的 capture 链已闭环：`func1.4` 把 `capture +0x08` 当成对象指针，并直接读取 `CompletionsRequest.model(+0x110)` 送进 `GetModelInfoFromKeyWithFallback(...)`。BYOM 在组 request helper 前会先解析一次 `completions_request.model`。
- `GetStreamingExternalChatCompletions -> func1` 主体没有 `getChatMessageTabModel` 这类并列分流；只要进入这条外部流式分支，文本主路径就会下沉到 `func1.4 -> getStreamingTextCompletion -> range1`。当前可见的提前退出来自前置报错，不是平行的第二条 chat-model producer。
- `GetModelInfoFromKeyWithFallback` 明确存在 `model_key == 0x146 && !allowBYOM => panic` 分支，而 `GetStreamingExternalChatCompletions.func1.4.WithAllowBYOM.1` 直接返回常量 `1`。BYOM 分支会显式开启 allow-BYOM 判定。
- `helper(+0x20/+0x28)` 来自 `fetchUserInfo` cache，与 `CompletionsRequest.model(+0x110)`、`request_type` map lookup、以及 helper 第 3/第 4 分量属于并列输入。
- `func1.4` 在 `bl getStreamingTextCompletion` 前会写一段 `sp+0x18..0x58` 的 caller-stack 参数块；`getStreamingTextCompletion` 入口直接读取这些槽位，再整体喂给 `BuildGenerateContentRequest`。
- 这颗 caller-derived int32 不是请求级 `provider_source` / `model_id` 本身。`ApiServerClient_.GetStreamingExternalChatCompletions` 里 `provider_source(+0x40)` 与 `model_id(+0x44)` 都来自别的输入。
- 这颗 int32（BYOM `+0x1c`，进入 `BuildGenerateContentRequest` temp struct 后是 `+0x78`）的更上游首先是 `HandleStreamingCommandRequest.request_source(+0x48)`；随后经 `getCompletionsForCommandOrTab -> BuildCompletionsRequest -> ApiServerClient_.GetStreamingExternalChatCompletions` 流到外发 `provider_source(+0x40)`，再进入 BYOM stack-arg block。`request_source` 是上游语义，`provider_source` 是下游承载位。
- `browser_subagent / knowledge_subagent` 这张表在当前 BYOM caller 上未命中：`func1.4` 在 call 前把 extra stack-arg block 的 `+0x50/+0x58` 清成 `0/0`；`BuildGenerateContentRequest` 随后从这里导出 temp struct 的 `+0x74` 去查 `DAT_108eb3ec0`。这张表属于 `agent` 顶层标签下的备用次级路由，不属于当前 BYOM `command` 路径。
- 枚举真值已补齐：`ProviderSource={0 UNSPECIFIED,1 AUTOCOMPLETE,4 COMMAND_GENERATE,5 COMMAND_EDIT,6 SUPERCOMPLETE,7 COMMAND_PLAN,9 FAST_APPLY,10 COMMAND_TERMINAL,11 TAB_JUMP,12 CASCADE}`；`CommandRequestSource={0 UNSPECIFIED,1 DEFAULT,7 PLAN,10 SUPERCOMPLETE,12 FAST_APPLY,13 TERMINAL,14 TAB_JUMP,16 CASCADE_CHAT}`。
- `HandleCommandOrTab` 本体已把映射显式写出：`PLAN(7)->7`、`SUPERCOMPLETE(10)->6`、`FAST_APPLY(12)->9`、`TERMINAL(13)->10`、`TAB_JUMP(14)->11`、`CASCADE_CHAT(16)->6`；其余请求源走 fallback 的 `4/5` 分流。
- fallback 的 `4/5` 分流由 `prompt.BuildCommandIntentInfo` 驱动，判断条件是 `CommandIntentInfo.selection` 的长度：非零时选 `4=COMMAND_GENERATE`，为零时选 `5=COMMAND_EDIT`。
- `BuildCommandIntentInfo` 在当前二进制里的业务 xref 只有 `HandleCommandOrTab` 一处，因此 `selection != "" -> COMMAND_GENERATE / else COMMAND_EDIT` 是 command/tab completion 主链的局部分流规则。
- **telemetry 承载层也给这条解释补了一个正交证据：** `CommandUsageMetadata` 自身会单独携带 `command(+0x20)`、`selection(+0x28)`、`request_source(+0x90)`、`provider_source(+0xa0)`、`command_prompt(+0x48)`、`prompt_components(+0x50)`；而 `redactCommandUsageMetadata` 当前可直接看到会清 `command / selection / completion / command_prompt / prompt_components`，但没有看到对应的 `provider_source(+0xa0)` 清零写入。换句话说，当前更稳的静态解释是：**`COMMAND_GENERATE / COMMAND_EDIT` 是一颗 route 标签，selection 则作为独立原始信号另存于 telemetry**，不是二者只能二选一保留。
- **客户端外发链也给了第三重交叉验证：** `telemetryclient.(*AntigravityClient).RecordCommandUsage` (`0x101819c90`) 当前 direct xref 到 `CommandUsageMetadata_builder.Build`（`0x10181a09c -> 0x101811930`），并且它在 builder 之前是把多颗独立入参分别装进不同槽位；配套地，`analytics_pb.RecordCommandUsageRequest` getter 现已确认 `command(+0x10..+0x20)`、`selection(+0x20..+0x30)`、`request_source(+0x30)`、`provider_source(+0x84)`、`command_prompt_components(+0x88)`、`supercomplete_trigger_condition(+0xa0)`。因此这里已经可以更稳地写成：**`selection` 与 `provider_source` 在客户端上报链里始终是并列字段，`COMMAND_GENERATE / COMMAND_EDIT` 并不是对 `selection` 的重命名。**
- **上报链的签名字符串也补上了参数顺序证据：** 现装二进制字符串里可直接看到 `RecordCommandUsage` 的函数签名片段为 `Metadata, string, string, CommandRequestSource, string, string, string, string, Model, StopReason, Language, ProviderSource, *UnifiedPromptComponents, *SuperCompleteFilterReason, []*PromptStageLatency, SupercompleteTriggerCondition, int`。这与上面的 getter / builder 布局互相印证：**`command`、`selection`、`request_source`、`provider_source` 本来就是并列入参**。
- **`ApiServerClientV2.RecordCommandUsage` 也把“中间会不会改 label”这件事排掉了：** 当前可见逻辑只是先做一次 `ShrinkPromptComponentsForTelemetry(...)`，随后就按原参数顺序直接转调 `telemetryclient.(*AntigravityClient).RecordCommandUsage(...)`；在这条 V2 包装层里，没有看到对 `selection` / `provider_source` 的重命名或重新判定。也就是说，**`COMMAND_GENERATE / COMMAND_EDIT` 这颗 route 标签在进入 telemetry client 之前已经定型**。
- **同一函数也顺手把 `command_prompt_components` 的真实形态钉出来了：** `ShrinkPromptComponentsForTelemetry` 当前业务 xref 只落 `ApiServerClientV2.RecordCommandUsage` 与 `ApiServerClient.RecordCommandUsage` 两处；它会 clone 一份 `UnifiedPromptComponents`，然后对 `command_intent_info.input_document(+0x28)` 与 `context_module_result.active_document(+0x20)` 分别做 `shrinkDocProto(...)`，对 `context_module_result.active_document_outline(+0x28)` 做 `shrinkDocumentOutline(...)`，并把 `retrieved_cci_with_subranges(+0x08..+0x18)` 按 limit 截断后继续清理若干 nested map 内的 `+0x18` 字符串槽位。因此这里现在可以更稳地写成：**`command_prompt_components` 是 telemetry-redacted 的 `UnifiedPromptComponents` clone，不是 raw prompt components，也不是与 `ContextModuleResult` 并列的另一套 context body。**
- **`ApiServerClient.RecordCommandUsage` 还对 `provider_source=TAB_JUMP(11)` 做了单独脱敏：** 现有反编译显示它在 logging/prototext 路径里会 clone 一份 `RecordCommandUsageRequest`，然后把 `selection(+0x20..+0x30)`、`completion(+0x58..+0x68)`、`prompt(+0x68..+0x78)` 清成 `0`，再做 `prototext.Format(&PTR_DAT_1079668c0, reqClone)`。因此当前更稳的解释是：**TAB_JUMP 在下游记录链里有额外的文本载荷收缩/脱敏规则**，但 `provider_source` 本身仍被保留。
- **产品语义层目前只找到“弱提示”，还没有 direct wiring：** 打包前端/JS 资源里当前可直接看到另一组枚举 `COMPLETION_METHOD_{GENERATE_CODE, COMPLETE_CODE, TRANSFORM_CODE, AUTOMATIC_GENERATION}`，命名上与 `COMMAND_GENERATE / COMMAND_EDIT` 最接近；但到目前为止，还**没有**在静态路径上把这组 `CompletionMethod` 与 command-tab 主链的 `provider_source` 直接接起来。因此这条线当前最多只能写成**语义上的近邻提示**，不能当成已证实映射。
- **`DAT_108eb3ec8` 不能再被压成 `ProviderSource` 的 lower-case 别名表：** 它至少在两个键上与 raw descriptor 正面冲突——`ProviderSource(6)=SUPERCOMPLETE`，但 `DAT_108eb3ec8(6)=tab`；`ProviderSource(12)=CASCADE`，但 `DAT_108eb3ec8(12)=agent_code_tracker`。因此更稳的函数级解释应改成：**`DAT_108eb3ec8` 是 builder-internal action-label 表，键空间与 provider-source-family 高度重叠，但不是 protobuf `ProviderSource` 的一一同名映射。**
- **这也同步纠正了两组分流白名单的命名：** `BuildCompletionsRequest` 那组 `{4,5,7,6,11,9,10}` 现在应直接读成 **`COMMAND_GENERATE / COMMAND_EDIT / COMMAND_PLAN / SUPERCOMPLETE / TAB_JUMP / FAST_APPLY / COMMAND_TERMINAL`**；`getCompletionsForCommandOrTab` 尾段 `{6,11}` 则应读成 **`SUPERCOMPLETE / TAB_JUMP`**，而不是此前误写的 `tab / tab_jump`。也就是说，这里更像一层 **supercomplete/tab-jump 特判**，不是笼统的 tab-family 分流。
- **同时，`HandleCommandOrTab` 这边那组 `{10,14,16}` 也终于能命名了：** 它对应 **`SUPERCOMPLETE / TAB_JUMP / CASCADE_CHAT`**。配合 `Server.HandleStreamingCommand` 对 `CommandRequestSource.String` 的调用，以及 `cmp w5,#0xa` / `cmp w5,#0x10` 这些现有反汇编分支，当前更稳的说法应改成：**控制流层面已经足够闭环；真正还值得继续追的，不再是 `DEFAULT(1)` 会不会分成 `4/5`，而是 `CommandIntentInfo.selection != \"\" -> COMMAND_GENERATE(4)` 这组命名语义为什么看起来与直觉相反。**
- **产品语义层还能再补一组交叉证据：** extension telemetry 已直接出现 `SUPERCOMPLETE_REQUEST_*`、`COMMAND_ACCEPTED/REJECTED/SUBMITTED/BOX_OPENED`、`TAB_JUMP_*`、`WS_CASCADE_BAR_*`、`WS_TERMINAL_INTEGRATION_FORCE_EXIT`；feature flags 又有 `TAB_TO_JUMP_ENABLED`、`SUPERCOMPLETE_*`、`CASCADE_*`、`COMMAND_PROMPT_CACHE_CONFIG`。这与上面的 `CommandRequestSource={PLAN,SUPERCOMPLETE,FAST_APPLY,TERMINAL,TAB_JUMP,CASCADE_CHAT}` 命名层面是相互吻合的，因此当前可以把这些枚举更稳地理解成**上游产品面标签**；但这仍不能替代 `request_source` 原始写点本身。
- 抓包里的模型配置槽位还能给这条解释再补一层：当前已见 `CHAT_MODEL_CONFIG -> MODEL_CHAT_11121`、`cascade-input-model-config -> MODEL_CHAT_23310`、`USE_SUPERCOMPLETE_MODEL -> MODEL_CHAT_10546`、`CHAT_MODEL_CONFIG.context_check_model_name -> MODEL_CHAT_11121`。这说明产品层至少已经把 **聊天 / Cascade(agent) / Supercomplete / 上下文检查** 分成不同的模型配置入口，与上面的 `request_source` 家族命名是同向的；但这仍属于产品层交叉证据，不是 `request_source` 原始写点。
- 本机 `Antigravity` exthost 日志又补了一层同向证据：`HandleStreamingCommand` 已直接报过 `tab_flash_lite_preview` / `tab_jump_flash_lite_preview` 容量不足，而 `SendUserCascadeMessage` 则报过 `MODEL_PLACEHOLDER_M26` 未知模型键。把这些日志名与上面的 feature-flag 槽位并在一起看，当前更稳的产品入口映射就是：**chat -> MODEL_CHAT_11121，supercomplete -> MODEL_CHAT_10546，cascade(agent) -> MODEL_CHAT_23310，tab-jump -> MODEL_PLACEHOLDER_M28，tab 系列另有 `tab_flash_lite_preview/tab_jump_flash_lite_preview` 这组本地模型名。**
- 上游扩展包本体的调用层也已经命中：`/Applications/Antigravity.app/Contents/Resources/app/out/jetskiAgent/main.js` 当前直接存在 `t.handleStreamingCommand(Ft, mt)`，且 `Ft = Ir(zWa, { document: Le.document, metadata: Le.metadata, editorOptions: Ir(ROa, Le.editorOptions), requestSource: Le.requestSource })`。这说明 `request_source` 并不是只停留在 telemetry / feature-flag 命名层，而是已经在**仓外 extension 的真实 RPC builder** 里显式进入 `HandleStreamingCommandRequest`；当前剩下的缺口是 `Le.requestSource` 在 UI/状态层的赋值源，而不是 Go 侧还能否继续闭环。
- 内置扩展 `/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/dist/extension.js` 的静态写点现在已经能落到具体类/方法：
  - `DefaultEditorCommandSession.getCommandStream(...)` → `CommandRequestSource.DEFAULT`
  - `TerminalCommandManager.getCommandStream(...)` → `CommandRequestSource.TERMINAL`
  - `SupercompleteProvider._getSupercompleteItems(...)` → `CommandRequestSource.SUPERCOMPLETE`
  - `TabJumpProvider._getTabJumpItems(...)` → `CommandRequestSource.TAB_JUMP`
- 这些 request 也各自带不同字段簇：`DEFAULT` 带 `selectionStartLine/selectionEndLine/commandText/requestedModelId`，`TERMINAL` 带 `terminalCommandData/requestedModelId/parentCompletionId`，而 `SUPERCOMPLETE/TAB_JUMP` 则都带 `diagnostics/supercompleteTriggerCondition/ignoreSupercompleteDebounce`。
- `SUPERCOMPLETE` 还不是单一路径：`CompletionProvider.getCompletion(...)` 当前在 Unleash flag **`USE_TOOL_CALL_PROVIDER`** 命中时，会提前走 `ToolCallProvider.provideToolCalls(...)`；而 `ToolCallProvider.providerToolCallsInternal(...)` 里也会构造同形态的 `HandleStreamingCommandRequest { requestSource = SUPERCOMPLETE, diffType = TMP_SUPERCOMPLETE, diagnostics, supercompleteTriggerCondition, ignoreSupercompleteDebounce }`。因此更稳的说法是：**扩展侧至少存在两条 `SUPERCOMPLETE` request builder——普通 supercomplete provider 与 tool-call provider 分支。**
- `ToolCallProvider` 这条分支的返回结构也已能直接落名：它不是直接返回文本补全，而是先从 `trajectory.steps[*].codeAction.actionSpec.command.replacementChunks` 抽出替换块，按当前位置依次 `attemptReplace(...)` 叠成 `actionSpecs`，再缓存进 `actionSequenceCache`（容量 **25**，键为 `completionId`）。每个 action 都带 `prereq.startText`；只有当前文档文本仍等于这颗 `startText` 时，`findValidAction()` 才会命中，随后再经 `targetContentToCompletion(...)` 还原成可展示 completion。
- `targetContentToCompletion(...)` 的分叉也已钉实：若最终 diff 相对当前行过远（到首尾未改动区的最近距离 **>4 行**），则直接构造 `CompletionType.TAB_JUMP`；否则返回 `CompletionType.SUPERCOMPLETE`。因此 `ToolCallProvider` 当前虽然请求侧仍挂在 `SUPERCOMPLETE`，但结果侧并不是固定输出 `SUPERCOMPLETE`，而是**在 `SUPERCOMPLETE / TAB_JUMP` 间二选一**。
- 运行时语义也已能进一步收敛：`providerToolCallsInternal(...)` 在发起 streaming request 前，先执行一次 `findValidCompletion(...)`，若本地 `actionSequenceCache` 已有匹配 `prereq.startText` 的下一步动作，就会**直接本地返回**；若未命中，才真正走 `handleStreamingCommand(...)`。而流式处理过程中，`handleResponse(..., finalized=false, ...)` 会先去掉 `replacementChunks` 的最后一块，仅缓存已稳定前缀；最终帧到达后再用 `handleResponse(..., finalized=true, ...)` 覆盖成完整 `actionSpecs`。这说明 `ToolCallProvider` 更像一条 **remote code-action plan + local step replay** 链，而不是普通文本 completion。
- `incrementIfExists(completionId)` 的作用也因此更明确：它只在用户接受 `SUPERCOMPLETE` 后被调用，用来把对应 `TabActionSpecSequence.currentIndex` 向前推进一格；下次 editor 再触发 completion 时，`findValidAction()` 就会尝试匹配同一 `completionId` 序列里的下一步 `actionSpec`。当前更稳的解释是：它服务于**多步编辑动作序列的连续接受**，不是一般意义上的 completion hit counter。
- 接受侧的差异也值得单独记一笔：`acceptCustomCompletion()` 当前只有在 `shownCustomCompletion.type===SUPERCOMPLETE` 时，才会在 `supercompleteProvider.accept(...)` 之后调用 `toolCallProvider.incrementIfExists(response.completionId)`；若同一 `ToolCallProvider` 分支返回的是 `TAB_JUMP`，则接受路径只走 `tabJumpProvider.accept(...)`，不会推进序列索引。也就是说，`ToolCallProvider` 的多步 action replay 当前是**绑在 SUPERCOMPLETE accept 上**的，而不是对所有其产出的 completion type 一视同仁。
- 对主扩展包 `dist/extension.js` 的 `requestSource:` 写位做完穷举后，当前 **5 处** 也已全部分类完：`DEFAULT x1`、`TERMINAL x1`、`SUPERCOMPLETE x2`、`TAB_JUMP x1`。到目前为止，未再出现第六种 `CommandRequestSource.*` 显式写点；同时对同一 bundle 的 `.requestSource=`、`[\"requestSource\"]=`、`['requestSource']=` 搜索结果都是 **0**，因此这 5 个写位当前更稳地应理解成 builder 内部直接写死的常量标签。
- 因而当前最稳的抽象是：在扩展主包里，`requestSource` 更像“**当前选中了哪条交互入口链**”的结果，而不是独立的一颗业务决策开关。换句话说，前端真正选择的是 **command / terminal / supercomplete / tab-jump** 哪条链，`requestSource` 只是这条链里被写死的标签。
- 对 inline completion 再往前看一层，真正的调度器是 `VscodeCompletionProvider -> CompletionProvider.getCompletion(...)`：它先按 `textChanged` 选 `TYPING / CURSOR_LINE_NAVIGATION` 作为 `SUPERCOMPLETE` 默认 trigger，若 `USE_TOOL_CALL_PROVIDER` 开启则直接短路到 `ToolCallProvider.provideToolCalls(...)`；否则会并行拉起 `supercompleteProvider.getSupercompleteItems(...)`、可选 `tabJumpProvider.getTabJumpItems(...)` 与 `quickActionProvider.getQuickActions(...)`，先做 fast-result race，再按 `supercomplete -> tabJump -> quickAction` 的顺序收尾。这说明 `SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION` 更像**同一 completion provider 树内部的并行候选**，不是更上游 UI 先选定的互斥单链。
- 入口层也可以继续落名：`TERMINAL` 这支由 `TerminalCommandManager` 绑定 `TERMINAL_COMMAND_OPEN -> createCommandPopup -> onDidSubmitInstruction -> getCommandStream(...)`；`DEFAULT` 则来自 `DefaultEditorCommandSession` / command popup 的 `handleSubmitInstruction -> getCommandStream(...)`。因此这两条已经不是抽象“编辑器/终端命令”，而是**具体 popup 提交链**。
- 这两条 popup 提交链与 manifest 也已能对上：`TERMINAL` 对应快捷键命令 `antigravity.prioritized.terminalCommand.open`，`DEFAULT` 对应 `antigravity.prioritized.command.open`；两者默认都绑在 `ctrl+i / cmd+i`，只是 `when` 条件分别要求 `terminalFocus` 与 `editorTextFocus`。
- follow-up 交互也可直接对齐到 manifest：`DEFAULT` 后续是 `antigravity.command.accept / antigravity.command.reject`（默认 `ctrl+enter / ctrl+backspace`，仅 editorTextFocus）；`TERMINAL` 后续是 `antigravity.terminalCommand.run / accept / reject`（默认 `ctrl+enter / alt+enter / ctrl+backspace`，仅 terminalFocus）。
- `DEFAULT` 的打开动作还不只来自快捷键：`InlineToolbarManager.showSelectionNudge()` 会在编辑器选区旁直接显示 `Edit / Chat / Hide selection actions` 三键，其中 `Edit` 的 `commandId` 就是 `COMMAND_OPEN`。同一条打开链会记录 `ProductEventType.COMMAND_BOX_OPENED`，并在弹出后执行 `triggerVimEscape()`、`clearUserSelection()` 与 `showModelTokenLimitWarningIfNecessary(...)`。
- 扩展激活阶段的初始化顺序也已能对齐这条入口：`dist/extension.js` 当前明确在 activation 流程里依次执行 `new CommandManager(e)`、`new TerminalCommandManager(e)`，随后调用 `InlineToolbarManager.getInstance().showSelectionNudge()`。因此 `DEFAULT / TERMINAL` 这两条 requestSource 路径不只是“某个零散功能点”，而是启动时就被注册好的核心交互链。
- `SUPERCOMPLETE / TAB_JUMP / ToolCall` 这几支当前也能落到 activation 主树：扩展启动时先 `const r = new VscodeCompletionProvider`，再 `registerInlineCompletionItemProvider({pattern:"**"}, r)`；而 `VscodeCompletionProvider` 构造函数里会一次性 new 出 `SupercompleteProvider / TabJumpProvider / ToolCallProvider / CompletionTriggerStateManager`。因此更稳的解释是：这三支不是彼此独立的懒加载入口，而是**同一颗 inline-completion provider 树**下的并列子路径。
- 若继续往更上游收紧，当前最短链路已经能写成：`registerInlineCompletionItemProvider({pattern:"**"}, new VscodeCompletionProvider)` → `onDidChangeTextEditorSelection/onDidChangeActiveTextEditor -> editor.action.inlineSuggest.trigger` → `provideInlineCompletionItemsInternal(...)` → `CompletionTriggerStateManager.checkAndUpdate(...)` 产出 `docUpdateState` → `_provideInlineCompletionItems(...) -> getCompletion(...)`。也就是说，`SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION / ToolCall` 的真正上游不是某颗额外 request builder 状态位，而是 **VS Code inline suggestion 生命周期 + trigger-state 机**。
- `_provideInlineCompletionItems(...)` 的内部决策顺序当前也已能直接落名：先对已显示的 `SUPERCOMPLETE / QUICK_ACTION` 走 `checkRetention(...)`；然后在 `!textChanged && AnnoyanceManager.checkRestriction() == BLOCK_NAVIGATION_RENDERS` 时直接中止；若进入 `getCompletion(...)`，则先后做 `quickAction 10ms race`、`supercomplete 10ms race`、`tabJump 10ms race`，之后再 `await supercomplete`，最后回补 `tabJump / quickAction`。因此这里不是模糊的“并行竞争”，而是一套明确的 **保留 -> 反打扰 -> 首帧竞速 -> 完整回补** 决策链。
- 调度参数这轮也已落实到代码行为：`getCompletion(...)` 在真正发请求前，先统一做一段 debounce——`AutocompleteSpeed.SLOW` 直接固定成 **1500ms**，否则取 Unleash `SUPERCOMPLETE_FAST_DEBOUNCE`，默认 **50ms**。同一时刻只保留最新一轮非 predictive completion：等待前会先 `this.abortController.abort()` 再新建 controller，因此新的 completion 触发会直接打断上一轮。
- `quickAction 10ms race` 能抢前的原因当前也已能直接落成：`QuickActionProvider.getQuickActions(...)` 只依赖本地 `languages.getDiagnosticsWithFixes(...)` 结果，接受条件是 `ENABLE_QUICK_ACTIONS` 开启、`getDisableTabToImport()` 未禁用、diagnostic severity 为 `Error`、且 fix 标题命中 whitelist regex（对 C/CPP 还可切到语言专用 import/include regex）。它不走 `handleStreamingCommand`，因此本质上是**本地 code-action 快速筛选**，天然适合被放在最前面的 10ms fast-path。
- `QuickActionProvider.render(...)` 当前也没有独立展示壳，而是直接复用编辑器的 `showTabToJumpWidget(...)` / `hideTabToJumpWidget()`；所以 `QUICK_ACTION` 在 UI 层与 `TAB_JUMP` 共享同一套轻量提示控件，只是载荷从 jump position 改成 `line/title`。
- `SupercompleteProvider.documentCache` 的限制也已能直接落名：只缓存 `text.length <= 20000` 的 `{uri, text}` 快照，容量上限 **14**，完全按字符串全等命中。它当前主要被用来过滤 supercomplete 本体与 converted autocomplete 的 revert 重现。
- 相关默认阈值现在也已落名：`AnnoyanceManager` 默认 `maxNavigationRenders=7`、`inlinePreventionThresholdMs=20000`、`inlinePreventionMaxIntentionalRejections=2`、`inlinePreventionMaxAutoRejections=4`，且四者都可由 Unleash number variant 覆盖。其返回值只有三档：`ALLOW_ALL / BLOCK_NAVIGATION_RENDERS / BLOCK_INLINE_RENDERS`。
- `SupercompleteProvider` 自身还有一组并发参数：`SUPERCOMPLETE_MAX_CONCURRENT_REQUESTS` 默认 **1**，大于 `1` 时会把 `autocompleteResultsBypassCacheCheck` 置真；非 predictive 路径会把 `AbortController` 放进 `abortControllers` 队列，超出并发上限时直接 `abort()` 最早的一条，predictive 路径则单独使用 `predictiveAbortController`。因此当前更稳的解释是：**普通 supercomplete 用队列限并发，predictive supercomplete 单独占一条可中断支路。**
- `checkRetention(...)` 的范围规则也已分开：`SupercompleteProvider` 使用 `MAX_LINE_RANGE_DISTANCE=2`，要求当前行仍落在 `min(range.start.line, originalLine)-2 .. max(range.end.line, originalLine)+2` 的 inclusive 窗口内；`QuickActionProvider` 则直接要求 `Math.abs(action.line-current.line) <= 3`。两者都共享 `COMPLETIONS_MAX_VALID_ACTIONS_BEFORE_DISMISS` 这颗变体阈值，默认 `5`。当前未见 `shownCustomCompletion?.type===TAB_JUMP` 的对称 `checkRetention(...)` 分支。
- `SUPERCOMPLETE / TAB_JUMP` 这两支当前也有明确 gating：`SupercompleteProvider._getSupercompleteItems(...)` 要求活动编辑器单光标同一行，并会附带 `diagnostics`，还能按 feature flag 决定是否附加 `clipboardEntry` / `intellisenseSuggestions`；`TabJumpProvider._getTabJumpItems(...)` 则还会额外检查 `TabPreferences.getTabToJump()`、`TAB_JUMP_ENABLED` 和 snooze 状态。它们都不是裸 RPC，而是**受 UI/feature gate 约束的 completion provider**。
- 这两颗输入字段的作用域也已精确到 builder：`IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 只会让 `SupercompleteProvider._getSupercompleteItems(...)` 把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；`SUPERCOMPLETE_USE_INTELLISENSE` 只会在同一条 builder 上写 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前 `ToolCallProvider.providerToolCallsInternal(...)` 没有对称写入，因此这两颗字段不应再被写成所有 `SUPERCOMPLETE` 分支共有的输入面。
- 同时要把一次“预热”与真正的请求字段写入分开：`_provideInlineCompletionItems(...)` 开头确实会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 打开时先调用 `ClipboardReader.readClipboard()`，但那一步只是更新本地 clipboard 状态；真正进入 protobuf 请求体的是后面 builder 里的 `clipboardEntry`。
- 这两颗输入字段的作用域也已精确到 builder：`IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 只会让 `SupercompleteProvider._getSupercompleteItems(...)` 把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；`SUPERCOMPLETE_USE_INTELLISENSE` 只会在同一条 builder 上写 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前 `ToolCallProvider.providerToolCallsInternal(...)` 没有对称写入，因此这两颗字段不应再被写成所有 `SUPERCOMPLETE` 分支共有的输入面。
- 同时要把一次“预热”与真正的请求字段写入分开：`_provideInlineCompletionItems(...)` 开头确实会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 打开时先调用 `ClipboardReader.readClipboard()`，但那一步只是更新本地 clipboard 状态；真正进入 protobuf 请求体的是后面 builder 里的 `clipboardEntry`。
- 这两颗输入字段的作用域也已精确到 builder：`IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 只会让 `SupercompleteProvider._getSupercompleteItems(...)` 把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；`SUPERCOMPLETE_USE_INTELLISENSE` 只会在同一条 builder 上写 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前 `ToolCallProvider.providerToolCallsInternal(...)` 没有对称写入，因此这两颗字段不应再被写成所有 `SUPERCOMPLETE` 分支共有的输入面。
- 另外，`SupercompleteProvider` 还会监听 `CompletionEventEmitter.TAB_JUMP_COMPLETION`，并把 tab-jump completion 重新标成 `SupercompleteTriggerCondition.TAB_JUMP_EDIT` 写回 supercomplete cache。这说明 `TAB_JUMP` 与 `SUPERCOMPLETE` 在扩展侧不仅共享 `HandleStreamingCommandRequest` 形状，还共享一部分 completion/cache 管线。
- 这颗 cache 的硬规则也已拆出来：`checkCache(...)` 只在 `COMPLETION_SPEED_SUPERCOMPLETE_CACHE` 开启时工作，并先清掉 **45s** 之外的旧条目；容量上限是 **8**。命中时会把命中的 completion 以新时间戳重新插回。排序由 `compareCacheEntries(...)` 控制，其中 `supercompleteTriggerCondition == TAB_JUMP_EDIT` 会始终排在普通条目前；而 `updateCache(...)` 在溢出淘汰时，若被挤掉的是一条 `TAB_JUMP_EDIT` 且距当前不足 **500ms**，还会尝试把它覆盖回队首普通条目。因此 `TAB_JUMP_EDIT` 当前不只是“能进 cache”，而是**享有短时优先级提升**。
- `checkCache(...)` 的命中几何条件也已落实到 helper：`supercompleteStillInRange(...)` 当前不是复用上面的 inclusive retention 窗口，而是要求 `selection.active.line > min(range.start.line, originalLine)-2` 且 `< max(range.end.line, originalLine)+2`；在整数行号上等价于更窄的 `min-1 .. max+1`。因此 triggerId/parentTriggerId 命中比普通 retention 更严格。
- `checkCache(...)` 的命中条件也有两类：一类是基于 `triggerId/parentTriggerId` 的命中（受 `SUPERCOMPLETE_CACHE_ON_PARENT_ID_KILL_SWITCH` 影响）；另一类是 `(shouldRetainSupercompleteRender && !intentionalRejections.includes(finalText))` 的普通保留命中。若传入了 parent position，还会走 `convertSupercompleteToAutocomplete(...)` 的兼容分支；同时 `SUPERCOMPLETE_ALWAYS_USE_CACHE_ON_EQUAL_STATE` 关闭时，还要求 `originalText == current document text` 才继续复用。
- `shouldRetainSupercompleteRender(...)` 的文本判定也已可直接写成：必须先满足 `response.characterDiff != nil` 且 `supercompleteStillInRange(...)`；若 `currentText == originalText` 则直接保留。否则会先验证 `originalText -> currentText` 是**纯新增、无删除**，再验证 `currentText -> finalText` 不会删除或覆盖这些新增字符。换句话说，当前 supercomplete cache 只允许“用户在原结果附近继续追加输入，而模型最终文本不踩掉这段新增”的保留命中。
- `convertSupercompleteToAutocomplete(...)` 的边界也已能直接写成：它要求 `finalText` 以前缀/后缀方式完整包住当前文档文本，只把中间那段净新增片段转换成 `InlineCompletionItem`；若净新增片段去空白后为空，则直接放弃。除此之外，流式响应里还存在 `midStreamSupercompleteToAutocomplete(...)` 与 `improvedMidStreamSupercompleteToAutocomplete(...)` 两条提前降格路径：它们会沿 `characterDiff` 扫到光标位置，在下一个 `INSERT` 片段上截取首个可接受前缀，抢先生成 `AUTOCOMPLETE`。因此这里的 `AUTOCOMPLETE` 兼容并不只是一条缓存 fallback，还包括**流中抢先渲染**。
- 旧版与 improved 版的区别现在也能直接写成：旧版 `midStreamSupercompleteToAutocomplete(...)` 只要求“当前偏移落在 `UNCHANGED` 片段，且下一片段是 `INSERT`”，输出基本是**保留前导空白后的首行插入文本**；improved 版 `improvedMidStreamSupercompleteToAutocomplete(...)` 则会先合并相邻同类 diff，再要求前方存在一段 `UNCHANGED` 上下文，并允许把“插入首段 + 下一行缩进空白”一起作为输出前缀，同时显式过滤纯空白结果。当前更稳的解释是：improved 版在保守性和多行适配上都比旧版更强。
- 两颗相关 flag 的实际分支也已落实：`MID_STREAM_AUTOCOMPLETE_IMPROVEMENTS_KILL_SWITCH` 打开时，代码当前反而走**旧版** `midStreamSupercompleteToAutocomplete(...)`；关闭时才走 `improvedMidStreamSupercompleteToAutocomplete(...)`。`SUPERCOMPLETE_DONT_FILTER_MID_STREAMED` 则只在 `gotMidStreamAutocomplete` 为真时生效：开启后会让最终 `createSupercompleteCompletionFromResponse(...)` 在该场景下跳过 `filterReason` 拦截，关闭时则即便中途已有 mid-stream autocomplete，最终 supercomplete 仍可能被 `filterReason` 过滤掉。
- `supercompleteTriggerCondition` 的赋值规则现在也能直接写出来：`CompletionProvider.getCompletion(...)` 会先按 `n.textChanged` 在 `TYPING` / `CURSOR_LINE_NAVIGATION` 之间为 `SUPERCOMPLETE` 选默认触发源；同一函数在 `TAB_JUMP_ON_ACCEPT_ONLY` 未拦截时，才会调用 `TabJumpProvider.getTabJumpItems(..., SupercompleteTriggerCondition.AUTOCOMPLETE_ACCEPT, ...)`。也就是说，若该 flag 开启且没有已接受 completion，则 tab-jump 会被前置拦下；之后若 tab-jump completion 被 supercomplete cache 复用，才会在内部改写成 `TAB_JUMP_EDIT`。
- 这颗枚举的全表当前也已可直接落名：`SupercompleteTriggerCondition = { UNSPECIFIED(0), AUTOCOMPLETE_ACCEPT(1), CURSOR_LINE_NAVIGATION(2), TYPING(3), FORCED(4), TAB_JUMP_ACCEPT(5), SUPERCOMPLETE_ACCEPT(6), TAB_JUMP_PREDICTIVE(7), AUTOCOMPLETE_PREDICTIVE(8), SUPERCOMPLETE_PREDICTIVE(9), TAB_JUMP_EDIT(10) }`。
- `predictiveTrigger(...)` 这条预测支路也会消费同一枚举家族：当已展示结果是 `AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP` 时，扩展侧会进一步尝试 `AUTOCOMPLETE_PREDICTIVE / SUPERCOMPLETE_PREDICTIVE / TAB_JUMP_PREDICTIVE` 这几种预测请求；这说明 `supercompleteTriggerCondition` 不只描述“当前用户操作”，还覆盖了扩展内部的预测性二次请求。
- 这组 gating 还可以再精确一点：`TabJumpProvider.getTabJumpItems(...)` 当前会在以下任一条件满足时被前置抑制：
  - `TAB_JUMP_ON_ACCEPT_ONLY` 开启且 `acceptedCompletion === NONE`
  - `acceptedCompletion === TAB_JUMP`
  - `!isCompletionAllowed(TAB_JUMP)`
  只有在这些条件都不成立时，才会真正发起 `AUTOCOMPLETE_ACCEPT -> TAB_JUMP` 请求。
- `SUPERCOMPLETE_DISABLE_TYPING_CACHE` 也已可直接落成条件：只有在 `textChanged && acceptedCompletion === NONE` 且该 flag 开启时，才会对普通 supercomplete 路径关闭 typing-cache 复用。
- 这些 gating 条件背后的状态对象也已经落名：扩展包里存在 `CompletionTriggerStateManager`，其字段当前可直接读成 `lastStr / lastPos / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`。`checkAndUpdate(editor, pos)` 会先返回一颗 `docUpdateState`：`{ textChanged, cursorMovedLine, cursorMovedChar, acceptedCompletion, lastAcceptedTriggerId, lastAcceptedOriginalTriggerId }`，然后立刻调用 `update()` 把内部 `acceptedCompletion` 重置为 `NONE`、`lastAcceptedTriggerId` 重置为空串。
- 对应的 accepted 写点也已补齐：`acceptedLastCompletion(...)` 会把 `acceptedCompletion` 记成 `AUTOCOMPLETE`；`acceptCustomCompletion()` 则会按 `shownCustomCompletion.type` 分别记成 `SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION`，其中 `TAB_JUMP` 还会额外保留 `originalTriggerId`。因此当前更稳的解释是：**`acceptedCompletion` 与两颗 triggerId 都是扩展内的短期触发状态，不是 protobuf 请求字段本身。**
- 这组值的字面量也已经能直接落名：`CompletionType = { NONE=\"none\", AUTOCOMPLETE=\"autocomplete\", SUPERCOMPLETE=\"supercomplete\", TAB_JUMP=\"tabJump\", QUICK_ACTION=\"quickAction\" }`。其中 `originalTriggerId` 只在 **tab-jump 快速返回** 分支显式出现：返回值形如 `{ type: TAB_JUMP, triggerId: 当前触发ID, originalTriggerId: f.triggerId, result: f }`，之后 `acceptCustomCompletion()` 会把这颗 `originalTriggerId` 继续传给 `markCompletionAccepted(O.TAB_JUMP, triggerId, originalTriggerId)`。
- `predictiveTrigger(...)` 还补了一层“后验过滤”规则：当当前候选是 `AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP` 时，扩展会继续尝试对应的 `*_PREDICTIVE` 请求；若当前候选本身是 `TAB_JUMP`，则在 `COMPLETION_SPEED_BLOCK_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE`、`COMPLETION_SPEED_BLOCK_TYPING_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE`、`COMPLETION_SPEED_BLOCK_NAVIGATION_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE` 这些 flag 命中且预测性 `SUPERCOMPLETE` 未返回时，会直接把这次 tab-jump 过滤掉。换句话说，`TAB_JUMP` 当前不仅受前置 gating 约束，还受**预测性 supercomplete 的后验压制**。
- 这条决策链在前端调试 UI 上也已有稳定镜像：`TabStatusProvider` 仅在 `hasDevExtension()` 为真时启用，状态栏文本固定只有 `Idle / sync~spin / Showing {type} / No completion` 四种；`CompletionDetailedViewProvider` 会缓存 `documentInfo / completionType / completionInfo / triggerId`，并额外收集最多 **10** 条 `filteredCompletions`。`generateDetailedView()` 当前支持 `QUICK_ACTION / SUPERCOMPLETE / TAB_JUMP` 三类详情，并会把 `AUTOCOMPLETE` 细分成 `Converted autocomplete` 或 `Midstream autocomplete`。因此它更像 completion 决策树的**dev-only 可视化面板**，不是新的业务数据源。
- `CompletionDetailedViewProvider` 的具体字段面也能直接对齐：`QUICK_ACTION` 详情只展示 `line / title / diagnosticName`；`SUPERCOMPLETE / TAB_JUMP` 会展示 request-side 的 `requestedModelId / requestSource / selection`，以及 response-side 的 `completionId / diff / filterReason / latency`。这进一步说明它是把同一套 completion 决策结果**投影成调试视图**，而不是另一条协议分支。
- 接受/反馈的差异这轮也已补齐：`acceptedLastCompletion(...)` 当前只会把 `AUTOCOMPLETE` 记成 accepted 并打 `AUTOCOMPLETE_ACCEPTED` 埋点；`acceptCustomCompletion()` 则会先对 `SUPERCOMPLETE / TAB_JUMP` 走 provider feedback，再分别执行 `supercompleteProvider.accept(...)` / `tabJumpProvider.accept(...)`，而 `QUICK_ACTION` 只有本地 `accept()` 与 `QUICK_ACTION_ACCEPTED` 埋点。当前因此可以更稳地写成：**AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION` 的接受反馈面并不对称**。
- 接受/反馈的差异这轮也已补齐：`acceptedLastCompletion(...)` 当前只会把 `AUTOCOMPLETE` 记成 accepted 并打 `AUTOCOMPLETE_ACCEPTED` 埋点；`acceptCustomCompletion()` 则会先对 `SUPERCOMPLETE / TAB_JUMP` 走 provider feedback，再分别执行 `supercompleteProvider.accept(...)` / `tabJumpProvider.accept(...)`，而 `QUICK_ACTION` 只有本地 `accept()` 与 `QUICK_ACTION_ACCEPTED` 埋点。当前因此可以更稳地写成：**AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP / QUICK_ACTION` 的接受反馈面并不对称**。
- 还有一条前端层边界：`/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都存在同形态的 provider 包装：`handleStreamingCommand(Ft)` 前都会先把 `{ document, metadata, editorOptions, requestSource }` 组进 `HandleStreamingCommandRequest`。因此 `request_source` 现在不只是在本机扩展主包里命中，而是已进入**共享的前端语言服务上下文接口**；剩余缺口主要是更上游组件 state 如何决定 `requestSource` 的值。
- 与之并行的还有一条 **chat-panel action** 支路：`out/media/chat.js` 里 `OpenConversationPicker` 当前映射到命令 `antigravity.openConversationPicker`，并标成 `DetectedByAntigravityIdeRunByChatClient`；这类动作走的是 `sendActionToChatPanel(...)` / action bus，而不是 `HandleStreamingCommandRequest.requestSource`。因此当前“命令/Cascade(Agent) 家族”至少已能拆成 **requestSource 请求链** 与 **chat-panel action 链** 两支。
- `chat-panel action` 链在前端本地也有自己的一套 state 处理：`chat.js` 里当前可直接看到 `sendActionToChatPanel` 的事件订阅（`Jtt("sendActionToChatPanel", ...)`），已命中的 action 至少包括 `startNewConversation`、`pollMcpServerStates`、`updateStateForCascadeFilesWithInIdeDiffs`；另有一颗 conversation state reducer 会处理 `setCascadeId`，在 `home / active` 间切换当前会话。因此这条链不只是“发动作给后端”，还会在前端本地直接驱动会话 UI 状态。
- `explainAndFixProblem` 这条 action 也已经能落成具体链路：`chat.js` 中对应 handler 会先把 `payload` 解成 item 列表；若 `!explainAndFixInCurrentConversation && 当前已有 cascadeId`，则先清当前会话，再以 `cascadeIdOverride:\"\"` 调 `_e(...)`；否则直接 `_e(...)`。而 `_e/sendMessage` 当前会组装 `{ metadata, cascadeId, items, media, artifactComments, fileDiffComments, cascadeConfig, clientType, agentScriptItem }`，必要时先调用 `startCascade()` 取新 `cascadeId`，再把消息真正送出。这说明至少有一类“解释/修复”动作当前是**chat action -> sendMessage / cascade conversation** 链，而不是 `HandleStreamingCommandRequest.requestSource` 链。
- `plan/cascadeConfig` 这条状态链也已能落名：`chat.js` 里当前存在 `cascadeConfigProvider`（局部函数 `wTe`），它会综合 `userStatusProvider.cascadeModelConfigData`、`customModelsState`、`chatParamsProvider`、当前 `requestedModel`、`conversationalPlannerMode`、`planningModeEnabled`、`cascadeMixinType` 等前端状态，生成一颗 `activeConfig = Be`。随后 `_e/sendMessage` 会把这颗 `cascadeConfig: Be` 原样带进消息请求体。这说明当前至少在前端侧，**plan / conversational planner / 自定义模型 override** 这组语义是沿 `cascadeConfigProvider -> sendMessage` 这条 conversation 配置链下沉的，而不是沿 `requestSource` 这一条枚举链下沉。**
- `planningModeEnabled` 的 UI 入口现在也能直接落名：`chat.js` 里存在 `zwe({ planningMode, setPlanningMode, ... })` 下拉控件，界面文案就是 `Planning / Fast` 两档，并显式把 `"Planning" -> fz.ON`、`"Fast" -> fz.OFF`。这说明前端对 planner 的第一层切换，当前是**显式 UI 模式切换**，不是隐藏的后端策略位。
- 这颗布尔位还会进入前端埋点：发送消息前，`chat.js` 会上报 `CASCADE_MESSAGE_SENT`，其中包含 `planning_mode_enabled: h ? "true" : "false"`。因此 `planningModeEnabled` 不只用于本地 UI 渲染，也被当作会话发送时的显式前端语义标签。
- 与 `planningModeEnabled` 并列的另一颗前端配置控件是 `tTe()`：它会通过 `setCascadeMixinType` / `setCustomAgentConfigPath` 驱动 `cascadeMixinTypeProvider / customAgentConfigPathProvider`，UI 选项当前明确是 `conversational / google / custom` 三档；只有在 `custom` 档时才会额外调用 `getAllCustomAgentConfigs()` 拉取可选配置。这说明前端至少把 **planner mode** 与 **mixin/custom-agent-config** 拆成两颗独立 UI 状态，而不是一颗混合的“agent mode”总开关。
- 组件树里的落点现在也够清楚了：`tFe / rFe / mot / kFe` 这一组输入框组件会直接消费 `planningMode / setPlanningMode / currentModelConfig`，而 `tTe()` 则是独立的 mixin/custom-config 选择器。也就是说，planner mode 与 mixin 这两颗配置当前在组件树上就是**两条并列的 UI 支路**。
- 共享前端包与主扩展包的职责边界也更清楚了：对本机应用包做静态计数后，`out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都只出现 **2 处** `handleStreamingCommand`（一处 wrapper、一处 Provider 导出）与 **1 处** `requestSource:`；而 `dist/extension.js` 则出现 **5 处** `handleStreamingCommand` / **5 处** `requestSource:`。因此当前最稳的说法是：**chat.js / jetskiAgent 更像共享上下文接口层，真正的显式 request builder 仍主要集中在扩展主包 `dist/extension.js`。**
- 这条边界还能再收紧成“只读不写”：在 `out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 里，`requestSource` 当前都只命中一次 `.requestSource` 读取和一次 `requestSource:` 透传到 `HandleStreamingCommandRequest` 的 wrapper；没有出现 `commandText: / requestedModelId: / selectionStartLine: / terminalCommandData:` 这类同级显式字段构造。因此共享前端层当前更像**消费并转发一个已带 `requestSource` 的参数对象**，而不是自己生成它。
- 进一步对这两份 bundle 做 consumer 级搜索后，当前也只命中：
  - **1 处** `handleStreamingCommand:` Provider 导出
  - **1 处** wrapper 内部 `t.handleStreamingCommand(...)` 调用
  - **0 处** `e8()/nf()` 解构 `handleStreamingCommand`
  - **0 处** `e8().handleStreamingCommand(...)` / `nf().handleStreamingCommand(...)` 直调
  这说明共享前端层里目前可见的 `handleStreamingCommand` 更像**被暴露的上下文接口**，而不是已在同 bundle 内被进一步消费并构造 `requestSource` 的终端调用点。
- 这条结论现在也有对称计数支持：`chat.js` 与 `jetskiAgent/main.js` 当前都精确呈现同一模式——`handleStreamingCommand=2 / export=1 / wrapperCall=1 / requestSourceRead=1 / requestSourceWrite=1 / directConsumer=0 / destructureConsumer=0`。因此它们不是两套独立实现，而更像共享语言服务接口在不同前端宿主里的同构封装。
- 再往前走一步，AST 级搜索也给出同样结论：对 `chat.js` 与 `jetskiAgent/main.js` 解析后，当前都**零命中** `VariableDeclarator(ObjectPattern <- e8()/nf())` 里包含 `handleStreamingCommand` 的解构消费，也**零命中** `e8().handleStreamingCommand(...)` / `nf().handleStreamingCommand(...)` 直调。这比单纯字符串搜索更能支持“共享前端层不在本 bundle 内继续消费该接口”。
- 同时也补出一条边界：`CASCADE_CHAT` 当前在扩展侧走的是 **`SendUserCascadeMessageRequest`** 独立 RPC，而不是 `HandleStreamingCommandRequest.requestSource`；`PLAN / FAST_APPLY` 在现有扩展 bundle 中仍未命中同级显式写点。因此 `request_source` 这条线现在不该再笼统写成“原始写点完全未知”，而应写成：**extension-side RPC builder 已部分闭环，剩余主要是更上游 UI/状态赋值源，以及尚未命中的 `PLAN / FAST_APPLY` 入口。**
- 这条 `CASCADE_CHAT` 分叉在扩展侧也已经能看到具体形状：`dist/extension.js` 当前会构造 `SendUserCascadeMessageRequest`，其中 `cascadeConfig.plannerConfig.planModel = 1008`，并可附带 `requestedModel`（`model` 或 `alias`）与 `plannerTypeConfig.conversational.agenticMode`。因此它更像**单独的 conversational/cascade RPC**，不应再和 `HandleStreamingCommandRequest.requestSource` 混成同一路。
- `FAST_APPLY` 在现有扩展 bundle 里的边界也更清楚了：当前能直接命中的仍是 `ChatIntentType.CHAT_INTENT_FAST_APPLY = 12` 与 `ContextUseCase.FAST_APPLY = 8` 这类 **chat/context 意图位**，但尚未命中 `CommandRequestSource.FAST_APPLY` 的同级显式写点。因此更稳的说法应是：**`FAST_APPLY` 在扩展侧当前更像一条 chat-intent / context-use-case 家族线索，而不是已经闭环到 `HandleStreamingCommandRequest.requestSource` 的入口。**
- 这一点现在也有直接计数级负证据：对内置扩展 `dist/extension.js` 与应用侧 `out/jetskiAgent/main.js` 做字符串扫描后，`CommandRequestSource.PLAN` 与 `CommandRequestSource.FAST_APPLY` 当前都是 **0 命中**。因此在现有本机应用包语料里，`PLAN / FAST_APPLY` 仍不能写成“已见扩展侧显式 requestSource 写点”。
- 与此同时，`chat.js` 里的 `explainAndFixProblem` action 已明确走 `sendMessage / startCascade / sendUserCascadeMessage` 这条对话链，而不是 `handleStreamingCommand`。这进一步支持：现阶段把 `FAST_APPLY` 更优先理解成**chat action / cascade conversation 家族线索**，比继续强行往 `requestSource` 映射要稳。
- `range1` 的两条入口在产品家族命名面也能进一步拆开：标准 chat 一支同时出现 `GetChatMessage / RecordChatPanelSession / SendActionToChatPanel`；命令/Agent 一支则同时出现 `HandleStreamingCommand / SendUserCascadeMessage / SmartFocusConversation / ShowConversationPicker`。因此把 `GetChatMessage.func3 -> range1` 理解成**聊天面板/对话消息流**，把 `GetStreamingExternalChatCompletions.func1.4 -> range1` 理解成**命令/Cascade(Agent) 流**，当前已属较稳的产品家族层证据。
- 再看扩展主包的显式发送面，这两支也不对称：`dist/extension.js` 里当前能直接命中 `client.handleStreamingCommand(...)` 与 `client.sendUserCascadeMessage(...)`，但 `GetChatMessage` 侧还只稳定命中到 `GetChatMessageRequestSchema` / `RecordChatPanelSessionRequestSchema` 这类 schema 字面量，未见与命令侧对称的 `.client.getChatMessage(...)` 字符串级调用点。因此当前更稳的静态读法是：**标准 chat 请求链更可能被包在 chat-panel / shared frontend 的更高层封装里**，而命令/Cascade 侧 builder 则直接暴露在扩展主包。
- shared frontend 的上下文对象也支持这条结论：`chat.js` 与 `jetskiAgent/main.js` 当前都稳定暴露 `getConversation(...)`、`getCascadeTrajectory(...)`、`streamAgentStateUpdates(...)`、`sendUserCascadeMessage(...)`、`handleStreamingCommand(...)`；其中 `getConversation(...)` 还会在缺少某个 client 时回退到 `getCascadeTrajectory(...)` 并补齐 step / generatorMetadata。换句话说，标准 chat UI 当前在前端更像**conversation / trajectory / state-updates 抽象层**，而不是直接围绕 `getChatMessage` 这一颗 lower-level RPC 组织。
- 同时，对当前 `antigravity2api` 仓库本体做 repo-wide 源码扫描后，`request_source / CommandRequestSource / HandleStreamingCommandRequest / SUPERCOMPLETE_REQUEST_* / COMMAND_ACCEPTED / TAB_JUMP_* / WS_CASCADE_BAR_* / WS_TERMINAL_INTEGRATION_FORCE_EXIT` 在现有 `go/ts/js/py` 源里仍是 **零命中**。因此这条线若继续追原始写点，优先级应放到**仓外 extension / 上游客户端源码**，而不是继续在本仓库里假设还有漏掉的显式映射。
- **同一段分支还多给了一条条件级证据：** `HandleCommandOrTab` 在 `cmp w5,#0xa` 后并不会无条件走特殊支路，而是还要再看 `supercomplete_trigger_condition(+0x90) == 3`；只有 **`request_source=SUPERCOMPLETE(10) && supercomplete_trigger_condition==3`** 才会和 **`request_source=CASCADE_CHAT(16)`** 一起落到 `0x101899860` 那条后续调用。`TAB_JUMP(14)` 虽在更早的 whitelist 里，但当前并不走这条分支，说明它的特判在别处。
- **又把上游 request 类型钉出来了：** `HandleCommandOrTab` 中那颗被 `proto.Clone(&PTR_DAT_10795a2e0, ...)` 克隆的输入对象，当前已可直接对齐为 `*language_server_pb.HandleStreamingCommandRequest`。配套 getter 也已落地：`GetRequestedModelId = +0x20`、`GetCommandText = +0x38`、`GetRequestSource = +0x48`、`GetParentCompletionId = +0x60`、`GetDiffType = +0x70`、`GetSupercompleteTriggerCondition = +0x90`、`GetTerminalCommandData = +0x98`。因此此前反复出现的 `*(req + 0x48)` 现在已经可以明确命名成 **`request_source`**；而 `*(req + 0x90)` 则是 **`supercomplete_trigger_condition`**，不宜再混成 provider/source 一类字段。
- **扩展主包侧的赋值形态也可直接收成硬边界：** 对 `/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/dist/extension.js` 做完穷举后，`requestSource:` 当前总计 **5** 处，且全部是 `DEFAULT x1 / TERMINAL x1 / SUPERCOMPLETE x2 / TAB_JUMP x1` 这五个枚举字面量；同一 bundle 内 `.requestSource=`、`[\"requestSource\"]=`、`['requestSource']=` 都是 **0 命中**。因此 extension builder 这一层当前更稳地应理解成：**`requestSource` 没有第二层动态覆写，只是各条固定入口链内部写死的常量标签。**
- **completion 状态机这一层也提供了同向负证据：** `CompletionTriggerStateManager.checkAndUpdate(...)` 当前产出的 `docUpdateState` 只稳定带 `textChanged / cursorMovedLine / cursorMovedChar / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`，并直接喂给 `VscodeCompletionProvider._provideInlineCompletionItems(...)`。换句话说，completion 上游状态对象本身**不携带 `requestSource`**；`SUPERCOMPLETE / TAB_JUMP` 这两类请求当前仍是由具体 provider 方法在更下游把常量标签写进 request。
- **再补一条服务端边界：** 在当前 `language_server_macos_arm` 里，`HandleStreamingCommand` 相关符号只稳定看到 `_LanguageServerService_HandleStreamingCommand_Handler`、`LanguageServerServiceHandler.HandleStreamingCommand-fm`、`Server.HandleStreamingCommand` 及其闭包；没有出现对称的本地 `LanguageServerServiceClient.HandleStreamingCommand` outbound builder。配套地，`HandleStreamingCommandRequest` 的 runtime type (`DAT_108beab20`) 当前 code xref 也只稳定落在 server handler 解码侧。于是当前更稳的静态解释是：**`request_source(+0x48)` 的原始赋值点很可能已经在当前 Go 版 language_server 之外**；本二进制里主要负责消费/分流它，而不是创建它。

### 25.6 fetchAvailableModels — 重大修正：POST 而非 GET

`fetchAvailableModels` (0x1014f07d0, 252B) ARM64 反汇编揭示了一个**重大修正**：

```
fetchAvailableModels(self, authParams, ctx) → (*FetchAvailableModelsResponse, error)

1. getCAICProject() → 获取 project ID
2. 创建 FetchAvailableModelsRequest
   → 设置 project 字段
3. doRequestAndUnmarshal(..., "fetchAvailableModels", request, responseType)
   → 调用 0x1014f90b0 (POST 函数！)
   → API 路径: "fetchAvailableModels" (20B, 0x10207f473)
4. 返回响应或错误
```

**重大修正：`fetchAvailableModels` 使用 POST（含请求体），而非此前文档中记录的 GET。**

请求体包含 `project` (= cloudaicompanion_project)，序列化后为：
```json
{"project":"<project-id>"}
```

紧邻的 `modelDetailsToClientModelConfig` (0x1014f08f0) 负责将服务端返回的模型详情转换为客户端使用的模型配置结构，提取多个字段：
- offset +0x70 (int32): 某个模型属性
- offset +0x59 (byte): 布尔标志
- offset +0x18 (byte): 布尔标志
- offset +0xb8 (pointer): 嵌套对象
- offset +0x58 (byte): 布尔标志
- offset +0x48-0x4f (2 pointers): 字符串字段
- offset +0x90-0x9f (2 pointers): 字符串字段
- offset +0xa0-0xaf (2 pointers): 字符串字段
- offset +0x24 (byte): 布尔标志
- offset +0x60-0x6f (2 pointers): 字符串字段
- offset +0x40 (pointer): 嵌套对象 → 提取 float32 at +0x08 和 pointer at +0x10

---

## 附录 C: GetStopPatternsForModel 完整映射

### C.1 PromptTemplaterType → 停止序列

函数确认于 0x100a5a650 (`chat_utils.GetStopPatternsForModel`)。

**调用链：**
```
GetChatMessage()
  → api_server_client.getStopPatternsForRequest()
    → chat_utils.GetStopPatternsForModel(model)
      → chat_utils.GetPromptTemplater(model)
        → templater.GetStopPatterns()
```

**4 个命名 Templater 实现：**

| Templater | GetStopPatterns 方法 |
|-----------|---------------------|
| `Llama3PromptTemplater` | `chat_utils.(*Llama3PromptTemplater).GetStopPatterns` |
| `ChatMLPromptTemplater` | `chat_utils.(*ChatMLPromptTemplater).GetStopPatterns` |
| `DeepseekPromptTemplater` | `chat_utils.(*DeepseekPromptTemplater).GetStopPatterns` |
| `ChatTranscriptPromptTemplater` | `chat_utils.(*ChatTranscriptPromptTemplater).GetStopPatterns` |

**已确认的 Stop Pattern 映射：**

> **✅ 勘误收口**: 这组值已经不是“公开模型格式的类比推测”。已直接从 templater 返回 slice 引用的 rodata 常量地址提取原始字节，因此 `CHATML / DEEPSEEK / LLAMA_3 / CHAT_TRANSCRIPT` 的返回值都已静态落地。

| PromptTemplaterType | 实际 Stop Patterns | 直接证据 |
|--------------------|-------------------|---------|
| **CHATML (3)** | `["<|im_end|>", "<|im_start|>"]` | `0x101fcb62c`(10B) + `0x101ff92f5`(12B) |
| **LLAMA_3 (2)** | `[]` | `(*Llama3PromptTemplater).GetStopPatterns` 直接返回空 slice |
| **CHAT_TRANSCRIPT (4)** | `[]` | `(*ChatTranscriptPromptTemplater).GetStopPatterns` 直接返回空 slice |
| **DEEPSEEK_V2 (5)** / **V3 (6)** | `["<｜end▁of▁sentence｜>"]` | `0x1020d0a77`(27B) |
| **LLAMA_2 (1)** / **UNSPECIFIED (0)** | 当前未见命名 templater 分支直接返回值 | `GetPromptTemplater` 当前反编译未落到额外命名实现 |

**Agent 模式附加：** `stop_sequences: ["</tool_code>"]`（init 正则 + `<tool_code_[^>]+>.*?</tool_code_[^>]+>` 变体）。

**FIM 补全附加：** `stop_sequences: ["<|cursor|>", "<|endofmiddle|>"]`

后处理：`language_server_defaults.RemoveStopPatterns` 从生成文本中移除 stop pattern 残余。源文件：`third_party/jetski/language_server/language_server_defaults/stop_patterns.go`。

### C.2 tool_code 正则

```go
regexp.Compile("<tool_code>(\\s*)<\\/tool_code>")  // init 0x1014e01c0
```

用于解析模型响应中的 `<tool_code>...</tool_code>` XML 块（Agent 模式工具调用）。2API 建议：Agent 模式透传时保留这些标签。

### C.3 bot-%s 命名

```go
fmt.Sprintf("bot-%s", modelIdentifier)  // GetChatMessage 0x1014e52d0, 字符串 0x101f7a03e
```

`%s` 来源：chatRequest 中的模型标识符。示例：`bot-gemini-2.0-flash`, `bot-claude-sonnet-4-5`。

### C.4 fetchPeopleInfo — People API URL

函数 0x1014f53c0 (1472B)，45 字节 URL 约束推导：

| 属性 | 值 |
|------|-----|
| URL | `https://www.googleapis.com/oauth2/v2/userinfo` (45 chars) |
| 方法 | GET |
| OAuth Scopes | `userinfo.email`, `userinfo.profile` |
| 返回 | `peopleAPIUserInfo` (JSON: email, name, picture 等) |
- 宿主 `sendAnalyticsAction` 当前还能继续按入口分层：`ANTIGRAVITY_EXTENSION_START` 属于主线程扩展启动记账；`EMPTY_WORKSPACE_PAGE_*` 来自空工作区欢迎页控制器的渲染/dispatch/最近工作区打开链，`recentFolderSource` 当前静态只见 `antigravity / vscode` 两值；`GOOGLE_WORKSPACE_REFRESH` 属于本地 workspace 枚举刷新；`CASCADE_PLUGIN_*` 来自 `antigravityPluginPage.setInput(...)`、plugin config modal 安装成功收敛、以及 `updateServerInConfigFile(...)` 启停链；`ONBOARDING_*` 来自 onboarding carousel 的完成/跳过/页面切换链，当前宿主页状态 `vZ` 至少有 `LANDING / LICENSE / CAROUSEL / LOGIN`，carousel 子页状态 `gy` 至少有 `MIGRATION_PROMPT / MIGRATION / CHOOSE_KEYBINDINGS / CHOOSE_THEME / AUTH / MANUAL_AUTH / CURSOR_DETECTED / VSCODE_DETECTED / JETBRAINS_DETECTED / TERMS_OF_USE / ANTIGRAVITY_AUTH / USAGE_MODE / AGENT_CONFIGURATION`，并由 `G/H` 两个映射函数分成宿主页级 `LANDING_PAGE / CAROUSEL_PAGE` 与 carousel 子页级 `CAROUSEL_* / CURSOR_DETECTED / VSCODE_DETECTED / JETBRAINS_DETECTED` 两层 analytics；`WS_SETTINGS_CHANGED_BY_USER` 来自设置控件基类 `tvd` 与唯一稳定子类 `PYn`，其 `settingId(label)` 当前已可按 `Tab`（如 `Tab Speed / Tab to Jump / Suggestions in Editor / Tab to Import`）、`Cascade`（如 `Auto Execution / Review Policy / Agent Auto-Fix Lints / Agent Gitignore Access`）和 `override-sensitive`（`TERMINAL_AUTO_EXECUTION_POLICY / ARTIFACT_REVIEW_POLICY / ALLOW_CASCADE_ACCESS_GITIGNORE_FILES`）三组归纳，显式 helper 对至少有 `Dzc/Bzc`、`Azc/kzc`、`rjt/Fdt`、`sjt/Idt`、`hma/fma`；`WS_CUSTOM_APP_ICON_*` 来自命令 `antigravity.customizeAppIcon` 打开的 modal 组件 `ZYn` 与其 `oci` 选项表，当前静态可见样式集合为 `CLASSIC / CLASSIC_LIGHT / RETRO / BLUEPRINT / HAND_DRAWN / SUNSET / VALENTINE / PIXEL_SURF`，并带一层 original build-quality 过滤；`ARTIFACT_VIEW_OPEN` 来自 artifact 视图打开链。
- `CASCADE_IMPRESSION_EVENT / CASCADE_CLICK_EVENT` 当前也已收紧：
  - `CASCADE_IMPRESSION_EVENT`
    - chat/jetski 两端都稳定落在 NUX 渲染组件（`cIe(...)` / `isn(...)`）
    - payload 为 `{ type: nux.analyticsEventName }`
  - `CASCADE_CLICK_EVENT`
    - 当前稳定命中的 `type` 至少有：
      - `open-past-conversation`
      - `delete-past-conversation`
      - `evergreen-toolbar`
      - `header-menu`
      - `header-customizations`
    - 其中 `evergreen-toolbar` 还会额外带 `icon`
  - 因此这两颗事件当前应分别理解为：
    - **NUX/提示曝光**
    - **会话列表/header/toolbar 点击**
- 宿主事件表里还有一组已稳定露名、但当前未继续逐项追 handler 的家族：
  - active conversation / notification dropdown：
    - `CASCADE_OPEN_ACTIVE_CONVERSATION_DROPDOWN`
    - `CASCADE_SELECT_ACTIVE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_NAVIGATE_ACTIVE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_SNOOZE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_TOGGLE_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_SELECT_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_NAVIGATE_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_DISMISS_NOTIFICATION_ON_DROPDOWN`
  - workflow/rule：
    - `CASCADE_WORKFLOW_OPEN`
    - `CASCADE_NEW_WORKFLOW_CLICKED`
    - `CASCADE_NEW_GLOBAL_WORKFLOW_CLICKED`
    - `CASCADE_WORKFLOW_REFRESH_CLICKED`
    - `CASCADE_RULE_OPEN`
    - `CASCADE_NEW_RULE_CLICKED`
    - `CASCADE_NEW_GLOBAL_RULE_CLICKED`
    - `CASCADE_RULE_REFRESH_CLICKED`
    - `CASCADE_IMPORT_RULES_FROM_CURSOR_CLICKED`
    - `WS_IMPORT_CURSOR_RULES_COMMAND_PALETTE`
- 当前最稳的归类是：
  - **dropdown 家族**
  - **workflow/rule 管理家族**
- 此外还有两组当前已能稳定归类、但尚未逐项闭环到具体 emit handler 的家族：
  - **trajectory share**
    - `CASCADE_TRAJECTORY_SHARE_CREATE_LINK`
    - `CASCADE_TRAJECTORY_SHARE_COPY_LINK`
    - 当前可见正证据是 jetski 侧 `createTrajectoryShare(...)` RPC 与 conversation share modal UI
  - **customizations / memories**
    - `CASCADE_CUSTOMIZATIONS_TAB_CHANGE`
    - `CASCADE_MEMORIES_EDIT`
    - `CASCADE_MEMORIES_VIEW`
    - 当前可见正证据是 jetski 侧 `customizations` 面板与 `openCustomizationsTab` 配置入口
- 当前同样已能稳定归类、但尚未逐项闭环到具体 emit handler 的，还有：
  - **active conversation / notification dropdown**
    - `CASCADE_OPEN_ACTIVE_CONVERSATION_DROPDOWN`
    - `CASCADE_SELECT_ACTIVE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_NAVIGATE_ACTIVE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_SNOOZE_CONVERSATION_ON_DROPDOWN`
    - `CASCADE_TOGGLE_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_SELECT_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_NAVIGATE_NOTIFICATION_ON_DROPDOWN`
    - `CASCADE_DISMISS_NOTIFICATION_ON_DROPDOWN`
  - **workflow / rule 管理面**
    - `CASCADE_WORKFLOW_OPEN`
    - `CASCADE_NEW_WORKFLOW_CLICKED`
    - `CASCADE_NEW_GLOBAL_WORKFLOW_CLICKED`
    - `CASCADE_WORKFLOW_REFRESH_CLICKED`
    - `CASCADE_RULE_OPEN`
    - `CASCADE_NEW_RULE_CLICKED`
    - `CASCADE_NEW_GLOBAL_RULE_CLICKED`
    - `CASCADE_RULE_REFRESH_CLICKED`
    - `CASCADE_IMPORT_RULES_FROM_CURSOR_CLICKED`
    - `WS_IMPORT_CURSOR_RULES_COMMAND_PALETTE`
- 此外还能再稳定归出两项 customizations 子家族：
  - `CASCADE_PLUGIN_PANEL_OPENED`
    - 与 `CASCADE_PLUGIN_PAGE_OPENED / INSTALLED / ENABLED / DISABLED` 同属 plugin/MCP 管理面
  - `CASCADE_CUSTOM_MODEL_EVENT`
    - 当前可见正证据是 jetski customizations 面板上的 `customModelsState / setSelectedModelConfig / supportsCustomModels / onAddCustomModel / onEditCustomModel`
    - 当前更应理解为 custom model 管理/切换事件
- 相对地，`WEBSITE_*` 与 `JB_*` 这两大组在当前本机应用包语料里仍主要只停留在 event enum surface；继续扫描 `workbench.desktop.main.js / jetskiAgent/main.js / chat.js` 后，仍未命中与 `EMPTY_WORKSPACE_* / ONBOARDING_* / CASCADE_PLUGIN_* / CASCADE_CLICK_EVENT` 同级的稳定 emit callsite。因此当前更应把它们标成 **枚举已知、调用面未收敛**，而不是已闭环的宿主 UI 家族。
- 与此相对，`WEBSITE_*` 与 `JB_*` 这两大组在当前本机应用包语料里仍主要只停留在 event enum surface；本轮未继续命中与 `EMPTY_WORKSPACE_* / ONBOARDING_* / CASCADE_PLUGIN_* / CASCADE_CLICK_EVENT` 同级的稳定 emit callsite，因此当前更应把它们标成 **枚举已知、调用面未收敛**，而不是已闭环的宿主 UI 家族。
