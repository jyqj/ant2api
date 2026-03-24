# RPC 端点图谱

## 完整 RPC 服务清单

### extension.js → language_server（本地 Connect RPC）

**LanguageServerService（核心功能）：**

| 方法 | 风控相关性 | 说明 |
|------|-----------|------|
| `RegisterGdmUser` | 高 | GDM 用户注册 |
| `AcceptTermsOfService` | 高 | TOS 接受 |
| `RecordAnalyticsEvent` | 高 | 分析事件上报 |
| `StartScreenRecording` | 高 | 屏幕录制 |
| `StreamUserTrajectoryReactiveUpdates` | 高 | 用户轨迹实时流；外层是 `reactive_component_pb.StreamReactiveUpdatesRequest/Response` generic diff 流，state 类型为 `jetski_cortex_pb.ImplicitTrajectory` |
| `GetCascadeTrajectory` | 中 | 获取 Cascade 轨迹（`GetCascadeTrajectoryRequest = { cascade_id=1, verbosity=2 }`；response 返回 `trajectory/status/num_total_steps/num_total_generator_metadata`） |
| `SignalExecutableIdle` | 中 | LS 空闲信号 |
| `UpdateDevExperiments` | 中 | 实验更新 |
| `GetUserSettings` / `SetUserSettings` | 中 | 用户设置 |
| `GetAllCustomAgentConfigs` | 低 | Agent 配置 |
| `ForceBackgroundResearchRefresh` | 低 | 后台研究刷新 |
| `ReconnectExtensionServer` | 低 | 重连 |
| `GetAllWorkflows` / `GetAgentScripts` | 低 | 工作流/脚本 |
| `GetCascadeNuxes` | 低 | NUX 引导 |
| `GetArtifactSnapshots` | 低 | 制品快照 |
| `CopyBuiltinWorkflowToWorkspace` | 低 | 内置工作流复制 |

**ExtensionServerService（IDE 交互）：**

| 方法 | 说明 |
|------|------|
| `ExecuteCommand` / `OpenSetting` | IDE 命令执行 |
| `SmartFocusConversation` | 对话焦点 |
| `ShowConversationPicker` | 对话选择器（request 带 `summaries/current_cascade_id/current_workspace_*`，response 带 `chat_message/selected_cascade_id/deleted_cascade_ids`） |
| `PushUnifiedStateSyncUpdate` | 统一状态同步（`UnifiedStateSync` 本体是 topic+row 字符串容器，不直接内嵌 `jetski_cortex` typed message） |
| `HandleAsyncPostMessage` | 异步消息处理 |
| `StartAudioRecording` / `GetCurrentAudioRecording` | 音频录制 |
| `RecordError` | 错误记录 |
| `RestartUserStatusUpdater` | 状态更新器重启 |
| `GetBrowserOnboardingPort` | 浏览器 onboarding |
| `TerminalResearchResult` | 终端研究结果 |

### language_server → Google Cloud（Seat Management，RPC）

| 方法 | 风控等级 | 说明 |
|------|---------|------|
| `GetUserStatus` | **致命** | 用户状态 + PlanInfo |
| `GetPlanStatus` | **致命** | 订阅计划状态 |
| `MigrateApiKey` | 高 | API Key 迁移 |
| `UpdateProfile` / `UpdateProfileVisibility` | 中 | 档案更新 |
| `UpdateCascadeWebSearchEnabled` | 中 | Web 搜索开关 |
| `BulkEditUserApprovalsInternal` | 低 | 批量审批 |

### language_server → Google Cloud（API Server，HTTP REST）

| 服务路径前缀 | 关键端点 |
|-------------|---------|
| PredictionService | :generateContent, :streamGenerateContent, :countTokens, :fetchAvailableModels |
| CloudCode | :loadCodeAssist, :recordClientEvent, :recordCodeAssistMetrics, :onboardUser |
| JetskiService | :fetchUserInfo, :setUserSettings, :checkUrlDenylist, :recordTrajectoryAnalytics |

已由仓内运行时 harness 覆盖的 9 条上游主线：
- **核心链**：`generateContent`、`countTokens`
- **核心控制面**：`fetchAdminControls`、`recordCodeAssistMetrics`、`recordClientEvent`
- **startup-layer**：`fetchUserInfo`、`fetchAvailableModels`、`loadCodeAssist`、`onboardUser`

逐项请求面摘要见 `docs/11-2api-checklist.md`。

---

## 完整拦截器链（5 层）

Extension.js → Language Server 的本地 RPC 经过 5 层拦截器：

```
请求方向 →→→→→→→→→→→→→→→→→→→→→→→→→→→→→→→→→→→

1. CsrfInterceptor          → CSRF token 验证（crypto.randomUUID）
   ├─ WrapUnary()            → 验证 unary 请求
   ├─ WrapStreamingClient()  → 验证客户端流
   ├─ WrapStreamingHandler() → 验证服务端流
   └─ validateRequest()      → 核心验证逻辑 (0x1010f5b80)

2. requestIDInterceptor      → 注入唯一请求 ID
   ├─ WrapUnary()            → unary 注入
   ├─ WrapStreamingClient()  → 客户端流注入
   └─ WrapStreamingHandler() → 服务端流注入

3. traceTaskInterceptor       → 注入 trace task 信息（含 deferred 清理）
   ├─ WrapUnary()            → unary 注入 + defer 清理
   ├─ WrapStreamingClient()  → 客户端流注入 + defer 清理
   └─ WrapStreamingHandler() → 服务端流注入 + defer 清理

4. LogErrorsServerInterceptor → 日志记录非 ConnectRPC 错误
   ├─ logIfNotConnectError()  → 过滤 ConnectRPC 框架错误
   ├─ WrapUnary()            → unary 错误日志
   └─ WrapStreamingHandler() → 流错误日志

5. NewSentryErrorInterceptor  → Sentry 错误上报
```

---

## 完整本地 RPC 拦截器链（7 层）

从 Go 符号表和 ARM64 反汇编完整还原本地 RPC 服务器的拦截器链：

```
extension.js (Connect RPC client)
  ↓
[1] CsrfInterceptor.WrapUnary → validateRequest()
    验证 x-codeium-csrf-token header
  ↓
[2] requestIDInterceptor.WrapUnary
    生成 UUID 请求 ID，存入 context
    (RequestIDFromContext 读取)
  ↓
[3] traceTaskInterceptor.WrapUnary  
    添加 trace task 信息到 context
  ↓
[4] validateInterceptor.WrapUnary
    Proto 消息验证（请求和响应的 protobuf 消息格式）
  ↓
[5] wireErrorInterceptor.WrapUnary
    Connect wire error 编码处理
  ↓
[6] LogErrorsServerInterceptor.WrapUnary
    非 Connect 错误日志记录（logIfNotConnectError）
  ↓
[7] SentryErrorInterceptor.WrapUnary
    错误上传到 Sentry + 替换用户可见的错误消息
  ↓
Language Server RPC handler
```

**每一层也有 WrapStreamingClient + WrapStreamingHandler 变体，用于流式 RPC。**

---

## CsrfInterceptor — 本地 RPC CSRF 保护

### validateRequest (0x1010f5b80, 396B)

ARM64 反汇编确认 CSRF 验证的完整流程：

```
validateRequest(self, request_header):
  1. 读取 self.csrf_token (offset +0x8) → 存储的 CSRF 令牌
  2. 若 csrf_token == nil → 跳过验证（允许请求）
  3. 从请求 header 中提取 "x-codeium-csrf-token" (20 bytes)
     → 调用 header.Values("x-codeium-csrf-token")
  4. 若 header 不存在 → 返回错误 "missing CSRF token"
  5. 若 header 存在 → memequal(stored_token, header_value, len)
     → 匹配成功 → 返回 nil（通过）
     → 匹配失败 → 返回错误 "invalid CSRF token"
```

**已确认字符串：**
- Header 名：`x-codeium-csrf-token` (0x10207fde7, 20 bytes)
- 缺失错误：`missing CSRF token` (0x102062e21, 18 bytes)
- 无效错误：`invalid CSRF token` (0x102062e33, 18 bytes)

**CsrfInterceptor 实现的 interceptor 接口方法：**
- `WrapUnary()` → 验证所有 unary 请求的 CSRF token
- `WrapStreamingClient()` → 验证客户端流请求的 CSRF token
- `WrapStreamingHandler()` → 验证服务端流请求的 CSRF token
- `validateRequest()` → 核心验证逻辑

每个从 extension.js 到 language_server 的本地 RPC 请求都必须携带 CSRF token（由 extension.js 中 `crypto.randomUUID()` 生成）。

---

## 完整 RPC 端点图谱 — 70+ 端点

### API Server Service（language_server → Google Cloud，HTTP REST）

| 端点 | 风控等级 | 用途 |
|------|---------|------|
| `RecordCompletions` | 高 | 补全数据上报 |
| `RecordCortexError` | 高 | Cortex 错误上报 |
| `RecordCortexCodingStepFeedback` | 高 | Cortex 编码步骤反馈 |
| `RecordOpportunities` | 中 | 补全机会上报 |
| `RecordSearchResults` | 中 | 搜索结果上报 |
| `RecordPinnedContext` | 中 | 固定上下文上报 |
| `RecordNewCortexPlan` | 中 | Cortex 计划上报 |
| `RecordProfilingData` | 高 | **性能分析数据上报** |
| `UploadErrorTraces` | 高 | **错误堆栈上报** |
| `LogFeedbackHybrid` | 中 | 混合反馈日志 |
| `BatchRecordUserLastUpdateTimes` | 中 | 批量用户更新时间 |
| `GetExtensionStats` | 低 | 扩展统计 |
| `GetStreamingModelAPITextCompletion` | 低 | 流式模型文本补全 |
| `CreateHybridDeploymentInternal` | 低 | 混合部署创建 |
| `RemoveHybridDeploymentInternal` | 低 | 混合部署删除 |

### Seat Management Service（language_server → Google Cloud）

> 说明：这一组是 **seat-management / 内部服务能力**，不是当前 `daily-cloudcode-pa.googleapis.com/v1internal:*` 这组 HTTP 端点。文档里保留它们，是为了说明 language_server 仍有更深的内部聚合/配额视图。

| 端点 | 风控等级 | 用途 |
|------|---------|------|
| `GetUserStatus` | **高** | 获取用户状态 + PlanInfo（seat-management / 内部聚合能力；不是当前 `cloudcode-pa` 上游 HTTP 端点） |
| `GetPlanStatus` | **高** | 获取订阅计划状态（seat-management / 内部能力，不是当前 `cloudcode-pa` HTTP 端点） |
| `MigrateApiKey` | 高 | API Key 迁移 |
| `UpdateProfile` | 中 | 更新用户档案 |
| `UpdateProfileVisibility` | 中 | 更新档案可见性 |
| `UpdateCascadeWebSearchEnabled` | 中 | Web 搜索开关 |
| `BulkEditUserApprovalsInternal` | 低 | 批量用户审批 |
| `DisconnectGithubAccount` | 低 | GitHub 断开 |
| `GetNetlifyAccountStatus` | 低 | Netlify 状态 |

### Language Server Service（extension.js → language_server，本地 RPC）

| 端点 | 风控等级 | 用途 |
|------|---------|------|
| `RegisterGdmUser` | 高 | GDM 用户注册 |
| `AcceptTermsOfService` | 高 | 服务条款接受 |
| `RecordAnalyticsEvent` | 高 | 分析事件上报 |
| `StartScreenRecording` | 高 | 屏幕录制启动 |
| `StreamUserTrajectoryReactiveUpdates` | 高 | 用户轨迹实时更新流；generic diff 外壳下的 state 类型是 `jetski_cortex_pb.ImplicitTrajectory`，`request.id` 对应 wrapped `traj.Trajectory` 的内部 `trajectory_id` |
| `GetCascadeTrajectory` | 中 | 获取 Cascade 轨迹（request=`{ cascade_id=1, verbosity=2 }`；response 含 `trajectory/status/num_total_steps/num_total_generator_metadata`） |
| `GetAllCascadeTrajectories` | 中 | 获取 trajectory 摘要 map（response=`trajectory_summaries: map<string, CascadeTrajectorySummary>`） |
| `GetUserTrajectory` | 中 | 按持久化 `trajectory_id` 拉取单条 `gemini_coder.Trajectory`；request 侧 `GetTrajectoryById -> saver.Load(id)`，save 链以 `wrapper.CascadeID()` 为 key 落盘，response 再把 loaded payload 的 `trajectory(+0x08)` 直接拷到 `GetUserTrajectoryResponse.trajectory`。request id 对应 persisted saver id（约等于 `cascade_id`），response `trajectory.trajectory_id` 对应内部 trajectory id |
| `GetUserTrajectoryDescriptions` | 中 | 返回 `ImplicitTrajectoryDescription[]`；`trajectory_id` 取自 `wrapper.TrajectoryID()`，`current` 由 `wrapper.CascadeID() == persistedId` 计算 |
| `GetUserTrajectoryDebug` | 低 | 调试视图：`mainline=ImplicitTrajectory`、`granular=Trajectory`、`supercomplete=SupercompletePromptTrajectory`（`mainline` 来自 active wrapper `GetTrajectory()` 列表；`granular/supercomplete` 来自当前 `CompletionProvider`，并统一经过 `utils.TruncateTrajectory`） |
| `SignalExecutableIdle` | 中 | 信号空闲状态 |
| `UpdateDevExperiments` | 中 | 开发实验更新 |
| `GetUserSettings` / `SetUserSettings` | 中 | 用户设置读写 |
| `ForceBackgroundResearchRefresh` | 低 | 后台研究刷新 |
| `GetAllCustomAgentConfigs` | 低 | 自定义 Agent 配置 |
| `ReconnectExtensionServer` | 低 | 重连扩展服务器 |
| `GetAllWorkflows` | 低 | 工作流列表 |
| `GetAgentScripts` | 低 | Agent 脚本列表 |

### Google Internal Services（language_server → Google Cloud）

| 端点 | 风控等级 |
|------|---------|
| `PredictionService/GenerateContent` | 致命 |
| `PredictionService/CompleteCode` | 致命 |
| `PredictionService/EmbedContent` | 高 |
| `CloudCode/RecordClientEvent` | 高 |
| `JetskiService/GetHealth` | 低 |

---

## 新发现的 RPC 端点（总计 90+）

**ApiServerService 新端点：**

| 端点 | 风控等级 | 说明 |
|------|---------|------|
| `RecordChat` | **高** | 聊天记录上报（非补全） |
| `RecordMQuery` | 中 | 搜索/模型查询记录 |
| `JoinWaitlist` | 低 | 加入等候列表 |

**LanguageServerService 新端点：**

| 端点 | 风控等级 | 说明 |
|------|---------|------|
| `GetUserMemories` | **高** | 获取用户记忆（服务端存储） |
| `StreamCascadeSummariesReactiveUpdates` | 中 | Cascade 摘要流式更新 |
| `GetCascadeTrajectoryGeneratorMetadata` | 中 | 轨迹生成器元数据（request=`{ cascade_id=1, generator_metadata_offset=2, include_messages=3 }`；response=`{ generator_metadata=1(*cortex_pb.CortexStepGeneratorMetadata) }`） |
| `BrowserValidateCascadeOrCancelOverlay` | 低 | 浏览器覆盖验证 |
| `ResetOnboarding` | 低 | 重置引导 |

**SeatManagementService 新端点：**

| 端点 | 风控等级 | 说明 |
|------|---------|------|
| `ListTeamDomainsInternal` | 低 | 列出团队域名 |
| `AddTeamDomain` | 低 | 添加团队域名 |

**KnowledgeBaseService（知识库，新发现整个服务）：**

| 端点 | 说明 |
|------|------|
| `IngestJiraData` | Jira 数据导入 |
| `AddGithubUsers` | GitHub 用户添加 |
| `ConnectKnowledgeBaseAccount` | 知识库账户连接 |
| `GetKnowledgeBaseItemsFromScopeItems` | 获取知识库项 |
| `IngestGoogleDriveData` | Google Drive 数据导入 |
| `UpdateConnectorConfig` | 连接器配置更新 |

**其他新发现服务：**

| 服务/端点 | 说明 |
|----------|------|
| `CodeIndexService/OpenSearchGetIndex` | 代码索引搜索 |
| `IndexService/GetEmbeddingsForCodeContextItems` | 上下文 embedding |
| `ModelManagementService/UpdateInferenceServer` | 推理服务器管理 |

---

## 新发现的 Google 内部 RPC 端点

除 REST API 外，二进制中还包含直接 gRPC 调用 Google 内部服务的端点：

| 端点 | 协议 | 说明 |
|------|------|------|
| `/google.internal.cloud.code.v1internal.PredictionService/GenerateContent` | gRPC | 内部生成内容 |
| `/google.internal.cloud.code.v1internal.CloudCode/RecordClientEvent` | gRPC | 内部事件上报 |
| `/google.internal.cloud.code.v1internal.JetskiService/GetHealth` | gRPC | 健康检查 |
| `/google.cloud.aiplatform.master.PredictionService/CompleteCode` | gRPC | 代码补全 |
| `/google.cloud.aiplatform.master.PredictionService/EmbedContent` | gRPC | 内容 embedding |
| `/exa.analytics_pb.AnalyticsService/RecordContextToPrompt` | Connect RPC | 上下文到提示记录 |
| `/exa.index_pb.IndexManagementService/GetRemoteIndexStats` | Connect RPC | 远程索引统计 |

---

## 新发现的 ExtensionServerService 端点

| 端点 | 风控等级 | 说明 |
|------|---------|------|
| `OpenAntigravityRulesFile` | 低 | 打开规则文件 |
| `OpenConfigurePluginsPage` | 低 | 打开插件配置 |
| `GetCurrentAudioRecording` | 中 | 获取当前音频录制 |
| `StartAudioRecording` | 中 | 开始音频录制 |
| `RestartUserStatusUpdater` | **高** | 重启用户状态更新器 |
| `GetBrowserOnboardingPort` | 中 | 浏览器引导端口 |
| `HandleAsyncPostMessage` | 中 | 异步消息处理 |
| `TerminalResearchResult` | 中 | 终端研究结果 |
| `ShowConversationPicker` | 低 | 显示对话选择器（request 带 `summaries/current_cascade_id/current_workspace_*`，response 带 `chat_message/selected_cascade_id/deleted_cascade_ids`） |
