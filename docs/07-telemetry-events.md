# 遥测事件体系

## RecordClientEvent 事件类型

```
EVENT_TYPE_ACTIVE_EDITOR_CHANGED
EVENT_TYPE_COMPLETION_SUPPRESSED
EVENT_TYPE_SHOW_NEXT_COMPLETION
EVENT_TYPE_SHOW_PREVIOUS_COMPLETION
EVENT_TYPE_COPILOT_STATUS
EVENT_TYPE_INDEXER_STATS
EVENT_TYPE_MEMORY_STATS
EVENT_TYPE_INTENT_MODEL_RUN
EVENT_TYPE_CANCEL
EVENT_TYPE_LOCAL_CONTEXT_RELEVANCE_CHECK
```

## 上报服务

| 服务 | 方法 | 重要性 |
|------|------|--------|
| CloudCode | RecordClientEvent | P0 |
| CloudCode | RecordCodeAssistMetrics | P0 |
| ProductAnalyticsService | RecordAnalyticsEvent | P1 |
| LanguageServerService | RecordAnalyticsEvent | P1 |
| ApiServerService | RecordCortexTrajectory | P2 |
| ApiServerService | BatchRecordCompletions | P2 |

## RecordCodeAssistMetrics — 2026-03-12 Live 基线

当前 1.20.5 live 抓包（`capture_20260312_112453.json`）里共捕获 **57** 条 `recordCodeAssistMetrics`：

- **全部**使用 `conversationOffered`
- **当前 live 已被 `conversationOffered` 完全取代**，未观察到 `inlineCompletionOffered`
- **当前 live 已被 `conversationOffered` 完全取代**，未观察到 `inlineCompletionAccepted`

`conversationOffered` 的来源分布：

- `initiationMethod = TAB`：45 条
- `initiationMethod = AGENT`：8 条
- `initiationMethod` 缺失：4 条，对应 `checkpoint`

这意味着当前 live 里，Tab 补全、Agent 聊天、Checkpoint 摘要都统一走 `conversationOffered`，而不是靠 `inlineCompletionOffered/Accepted` 区分。

---

## 完整遥测事件清单（补充）

除已知事件外，二进制中还发现以下遥测方法：

| 方法 | 说明 | 风控相关性 |
|------|------|-----------|
| `RecordOpportunities` | 记录补全机会 | 高 — 用于计算真实使用率 |
| `RecordSearchResults` | 记录搜索结果 | 中 |
| `RecordPinnedContext` | 记录固定上下文 | 低 |
| `RecordNewCortexPlan` | 记录新 Cortex 计划 | 低 |
| `RecordProfilingData` | 记录性能分析数据 | 中 — 含延迟统计 |
| `RecordCompletions` | 批量记录补全 | 高 — BatchRecordCompletions |

---

## extension.js 产品事件（29 种）

**高风控：** ANTIGRAVITY_EXTENSION_ACTIVATED, LS_STARTUP, LS_FAILURE, AUTOCOMPLETE_ACCEPTED, SUPERCOMPLETE_REQUEST_SUCCEEDED/FILTERED/NO_RESPONSE/CACHE_HIT

**中风控：** COMMAND_ACCEPTED/REJECTED/SUBMITTED/BOX_OPENED, TAB_JUMP_* (5种)

**低风控：** WS_CASCADE_BAR_* (3种), WS_*_COMMIT_MESSAGE_* (3种), BROWSER_OPEN, OPEN_CHANGELOG, USING_DEV_EXTENSION, CHAT_TOGGLE_FOCUS_INSERT_TEXT, WS_TERMINAL_INTEGRATION_FORCE_EXIT

统一发送口是：`ProductAnalyticsLogger.logEvent(...) -> commands.executeCommand("antigravity.sendAnalyticsAction", eventName, payload, Number(durationMs), experiments)`。

`logFrequentEvent(...)` 不是独立上报链；它只在 Unleash `RECORD_PRODUCT_EVENT` 放行时转发到 `logEvent(...)`。

扩展侧显式 payload 只有三类：
- `BROWSER_OPEN.source`
- `SUPERCOMPLETE_FILTERED.reason`
- `TAB_JUMP_FILTERED.reason`

扩展侧显式 duration 只有三类：
- `ANTIGRAVITY_EXTENSION_ACTIVATED`
- `LS_STARTUP`
- `BROWSER_OPEN`

当前未见任何 `ProductEventType` 调用把 `includeExperiments` 置为 `true`。

宿主 `workbench.desktop.main.js` 还直接调用同一条 `antigravity.sendAnalyticsAction(...)`，因此扩展里的 29 个 `ProductEventType` 不是全应用 analytics 全表。

宿主侧稳定事件家族包括：
- `ANTIGRAVITY_EXTENSION_START`
- `EMPTY_WORKSPACE_PAGE_*`
- `GOOGLE_WORKSPACE_REFRESH`
- `CASCADE_PLUGIN_*`
- `ONBOARDING_INSTALL_EXTENSIONS` / `agy_onboarding_completed` / `WS_SKIPPED_ONBOARDING`
- `WS_SETTINGS_CHANGED_BY_USER`
- `WS_CUSTOM_APP_ICON_*`
- `ARTIFACT_VIEW_OPEN`

宿主侧稳定 payload 形态包括：
- `recentFolderSource / recentFolderCount`
- `workspace_type / num_workspaces`
- `plugin_id`
- `extensionIds`
- `page / carouselStep`
- `oldValue / newValue / settingId`
- `cascade_id / artifact_num_characters`

宿主侧稳定 duration 还包括：
- `ANTIGRAVITY_EXTENSION_START`
- `GOOGLE_WORKSPACE_REFRESH`
- `ONBOARDING_INSTALL_EXTENSIONS`（失败时显式传 `-1`）

宿主侧入口家族分层如下：
- `EMPTY_WORKSPACE_PAGE_*`
  - `EMPTY_WORKSPACE_PAGE_OPENED`
  - `EMPTY_WORKSPACE_PAGE_OPEN_FOLDER_CLICKED`
  - `EMPTY_WORKSPACE_PAGE_RECENT_FOLDERS_CLICKED`
  - `recentFolderSource` 当前只见 `antigravity / vscode`
- `GOOGLE_WORKSPACE_REFRESH`
  - 统计 `workspace_type / num_workspaces`
- `CASCADE_PLUGIN_*`
  - `CASCADE_PLUGIN_PAGE_OPENED`
  - `CASCADE_PLUGIN_INSTALLED`
  - `CASCADE_PLUGIN_ENABLED / DISABLED`
  - 稳定 payload 是 `plugin_id`
- `ONBOARDING_*`
  - `ONBOARDING_INSTALL_EXTENSIONS`
  - `WS_SKIPPED_ONBOARDING {page, carouselStep}`
  - `agy_onboarding_completed`
  - 宿主页状态：`LANDING / LICENSE / CAROUSEL / LOGIN`
  - 宿主页映射：`LANDING -> LANDING_PAGE`，`CAROUSEL -> CAROUSEL_PAGE`
  - carousel 子页状态：`MIGRATION_PROMPT / MIGRATION / CHOOSE_KEYBINDINGS / CHOOSE_THEME / AUTH / MANUAL_AUTH / CURSOR_DETECTED / VSCODE_DETECTED / JETBRAINS_DETECTED / TERMS_OF_USE / ANTIGRAVITY_AUTH / USAGE_MODE / AGENT_CONFIGURATION`
  - 页面事件分成两层：`LANDING_PAGE / CAROUSEL_PAGE` 与 `CAROUSEL_* / CURSOR_DETECTED / VSCODE_DETECTED / JETBRAINS_DETECTED`
- `WS_SETTINGS_CHANGED_BY_USER`
  - 由设置控件基类 `tvd.s(oldValue,newValue)` 统一发送
  - payload 固定为 `oldValue / newValue / settingId`
  - `settingId` 当前可分为 `Tab / Cascade / Shared / override-sensitive`
  - 已落名 helper 对：`Tab Speed -> Dzc/Bzc`、`Tab to Jump -> Azc/kzc`、`Auto Execution -> rjt/Fdt`、`Review Policy -> sjt/Idt`、`Agent Gitignore Access -> hma/fma`
- `WS_CUSTOM_APP_ICON_*`
  - 入口命令：`antigravity.customizeAppIcon`
  - modal 组件：`ZYn`
  - 选项表：`oci`
  - 样式集合：`CLASSIC / CLASSIC_LIGHT / RETRO / BLUEPRINT / HAND_DRAWN / SUNSET / VALENTINE / PIXEL_SURF`
      - `CLASSIC` 永远保留
      - `ORIGINAL_INSIDERS / ORIGINAL_NEXT` 只在对应 build quality 命中时保留
      - 非 original 样式则常规展示
  - `ARTIFACT_VIEW_OPEN`：artifact 视图打开时发送；payload 带 `cascade_id / artifact_num_characters`。

### Cascade UI 事件

`CASCADE_IMPRESSION_EVENT` 是 NUX / 气泡提示曝光事件，稳定 payload 形态为 `{ type: nux.analyticsEventName }`。

`CASCADE_CLICK_EVENT` 是会话列表 / header 菜单 / evergreen toolbar 点击事件。当前稳定 `type` 至少包括：
- `open-past-conversation`
- `delete-past-conversation`
- `evergreen-toolbar`
- `header-menu`
- `header-customizations`

其它宿主 UI 事件家族可直接归类为：
- **trajectory share**
  - `CASCADE_TRAJECTORY_SHARE_CREATE_LINK`
  - `CASCADE_TRAJECTORY_SHARE_COPY_LINK`
- **customizations / memories**
  - `CASCADE_CUSTOMIZATIONS_TAB_CHANGE`
  - `CASCADE_MEMORIES_EDIT`
  - `CASCADE_MEMORIES_VIEW`
- **plugin / custom-model 管理面**
  - `CASCADE_PLUGIN_PANEL_OPENED`
  - `CASCADE_CUSTOM_MODEL_EVENT`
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

`WEBSITE_* / JB_*` 当前只确认到 **event enum surface**，调用面未收敛，不与上述已闭环的宿主 UI 事件家族混写。

---

## Sentry 错误上报系统

### ExperimentSentryPayload — 可配置的采样率

```protobuf
message ExperimentSentryPayload {
  fixed64 sample_rate = 2;                                    // 全局采样率
  map<string, fixed64> procedure_to_sample_rate = 3;          // 按 RPC 方法的采样率
  map<string, fixed64> error_match_to_sample_rate = 5;        // 按错误模式的采样率
  map<string, fixed64> memory_usage_to_sample_rate = 1;       // 按内存用量的采样率
  // update_sample_rate (field 1, oneof) — 动态更新采样率
}
```

### Sentry 上传函数链

```
UploadToSentry(err)                              → 主入口，带 stack depth
UploadToSentryContext(ctx, err)                   → 带 context
UploadToSentryOnce(err)                           → 同一错误只上报一次
UploadToSentryWithoutStackDepthContext(ctx, err)  → 不含堆栈深度
UploadToSentryWithoutStackDepthHub(hub, err)      → 指定 hub
```

### 日志输出

```
"sentry sample rate: %f"     → 当前采样率
"sentry event id: %s"        → 上报事件 ID
"sentry event id: <nil>"     → 上报失败

// Sentry 的 TracesSampler 和 rate limiting
"Dropping transaction: TracesSampler returned rate: %f"
"Dropping transaction: TracesSampleRate out of range [0.0, 1.0]: %f"
```

**风控意义：** Sentry 上报携带完整的 Go 堆栈信息、错误消息、上下文。如果 2API 产生了与真实 Antigravity 客户端不同的错误模式（比如 proto 解析错误、未知字段错误），这些会被上报到 Sentry 并被 Google/Codeium 工程师看到。**ExperimentSentryPayload 是服务端推送的**，意味着服务端可以动态调整特定 RPC 方法或错误模式的采样率来针对性监控。

---

## Sentry 错误拦截器 — uploadToSentryAndEncodeError

`uploadToSentryAndEncodeError` (0x10165bfe0, 908B) 流程：

```
uploadToSentryAndEncodeError(self, error, connectError, isConnectError, rpcMethod, rpcMethodLen, sentryEvent, hasSentryEvent, extra):
  1. 若 error == nil → 返回 nil（无错误）
  2. 检查是否为 Connect 错误:
     - 调用 connectrpc.IsConnectError(error)
     - 提取错误代码 (connectrpc.CodeOf(error))
  3. 判断是否应上传到 Sentry:
     - 检查 isConnectError && (code | 0x4) == 0x7
       → 若条件满足，跳过 Sentry 上传（特定 Connect 错误码不上报）
     - 否则调用 sentry.CaptureException 并获取 eventID
  4. 检查 self.disable_telemetry (offset +0x9, byte):
     - 若 telemetry 已禁用 → 直接返回原始错误，不修改
     - 若 telemetry 已启用 → 继续
  5. 在 RPC 方法列表中查找当前 RPC 方法名:
     - 遍历 self.rpc_methods_list (offset +0x10, slice)
     - 使用 memequal 比较方法名
  6. 若找到匹配:
     - 构建用户友好的错误消息:
       "an internal error occurred" (26 bytes)
     - 若有 Sentry eventID:
       附加 " (error ID: %s)" (15 bytes)
     - 最终格式: "an internal error occurred (error ID: <sentry-event-id>)"
  7. 包装为 Connect error 返回
```

**已确认字符串：**
- `an internal error occurred` (0x1020c69c6, 26 bytes)
- ` (error ID: %s)` (0x102032f33, 15 bytes)

---

## computeApiKeyFromMetadata (0x10165bef0, 240B)

```
computeApiKeyFromMetadata(metadata_interface, metadata_value):
  1. 若 metadata_interface == nil → 返回 ("", "")
  2. 通过 metadata interface vtable +0x18 调用方法（获取实际 metadata 对象）
  3. 从 metadata 对象提取 api_key:
     - 读取 offset +0xe0 的 (ptr, len) 对
     - 这是 Metadata.api_key 字段
  4. 返回 (api_key_ptr, api_key_len)
```

**风控意义：** 所有通过 Sentry 上报的错误都会附带 `api_key`，使 Google 能够将错误关联到具体用户账户。

---

## Google API 速率限制

二进制中存在 `rateLimitExceeded` 字符串和 `googleapi: Error %d:` 格式串，这是 Google API 标准错误处理：

```
rateLimitExceeded              → Google API 429 错误码的 reason 字段
"googleapi: Error %d: "       → 标准 Google API 错误格式化
"failed_precondition"         → gRPC FAILED_PRECONDITION 状态码
"INADEQUATE_SECURITY"         → TLS 安全级别不足
```

---

## Clearcut 内部 Logging 框架

**结论：活跃使用，但 2API 无需实现。**

- `Failed to send error to Clearcut: %v` — 运行时错误上报
- `events to Clearcut` — 事件提交
- 框架来源：`wireless/android/play/playlog/proto/clientanalytics.pb.go`
- Clearcut 是 Google Play Analytics 管线，用于遥测，非请求关键路径

**JsClientInfo_UserAgentClientHints：** 为 Clearcut 遥测收集（Architecture, Bitness, Mobile, Model, Platform, PlatformVersion, UaFullVersion, UaList），不影响 API 认证。2API 无需伪造。
