# 服务端策略控制

## FetchAdminControls — 服务端策略控制（静态/内部 schema 为 13 个字段）

缓存在 `Cache[FetchAdminControlsResponse]`（5 分钟 TTL），token 变更时刷新。

```protobuf
// FetchAdminControlsRequest
message FetchAdminControlsRequest {
  string project = 1;  // = cloudaicompanion_project
}

// FetchAdminControlsResponse (13 fields from getter methods)
message FetchAdminControlsResponse {
  bool disable_telemetry = ?;
  bool disable_feedback = ?;
  RecitationPolicy recitation_policy = ?;
  GroundingType grounding_type = ?;  // enum
  bool secure_mode_enabled = ?;
  McpSetting mcp_setting = ?;
  TurboModeSetting turbo_mode_setting = ?;
  BrowserSetting browser_setting = ?;
  PreviewFeatureSetting preview_feature_setting = ?;
  AgentSetting agent_setting = ?;
  CliFeatureSetting cli_feature_setting = ?;
  bool strict_mode_disabled = ?;
  bool admin_controls_applicable = ?;
}
```

**风控意义：** 这些字段仍然有静态/内部 schema 价值；但当前 1.20.5 live 抓包里，`fetchAdminControls` 的真实请求面已经收口为 **POST** `{"project":"..."}`，且现有样本响应体是 `{}`。

`fetchAntigravityAdminControls(...)` 的**当前 live 请求面**：
- `POST /v1internal:fetchAdminControls`
- body: `{"project":"<cloudaicompanion_project>"}`
- headers: 当前样本只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`
- response: 2026-03-12 样本当前都是空对象 `{}`，因此不要再把“13 字段响应”写成当前上游必然返回的 live 形态

---

## GetUserStatus — 用户状态与许可证

三个独立的 protobuf 服务涉及用户状态：

| 服务 | 包 | 请求 → 响应 |
|------|---|-------------|
| GetUserStatus | seat_management_pb | GetUserStatusRequest → GetUserStatusResponse |
| GetUserStatus | language_server_pb | GetUserStatusRequest → GetUserStatusResponse |
| RestartUserStatusUpdater | extension_server_pb | RestartUserStatusUpdaterRequest → RestartUserStatusUpdaterResponse |

```protobuf
message GetUserStatusResponse {
  UserStatus user_status = ?;
  PlanInfo plan_info = ?;
}

message OnboardUserStatus {
  StatusCode status_code = ?;  // enum
  string display_message = ?;
  string message_title = ?;
  string help_link = ?;
  // has oneof wrappers
}
```

`AntigravityAuth.OnboardUser(...)` 走 startup-layer `POST /v1internal:onboardUser`；body 为 `tierId + metadata{ide_type, ide_version, ide_name, platform}`，头部沿用 startup-layer 的 `Authorization / Content-Type / User-Agent / X-Goog-Api-Client / Client-Metadata`；成功路径从 `response.cloudaicompanionProject` 取 project，兼容 `{"id":"..."}` 或直接 string。

### GetUserStatus 实现分析 (0x1014f61f0, 652B)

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

> 重要边界：这描述的是 **language_server 内部/本地聚合能力**，不是当前 live `loadCodeAssist` 或 `fetchUserInfo` 的上游响应面。2026-03-12 抓包中，`loadCodeAssist` 不含 `planInfo/userStatus`，`fetchUserInfo` 只返回 `userSettings + regionCode`。

---

## PlanInfo — 订阅与配额控制（20+ 字段，静态/内部聚合）

`PlanInfo` 决定用户能使用哪些功能和配额，是最重要的服务端策略之一。

> 重要边界：这里描述的是 **静态 schema / language_server 内部聚合对象**，不是当前 live `loadCodeAssist` 或 `fetchUserInfo` 直接返回的上游字段。

```protobuf
message PlanInfo {
  string teams_tier = ?;
  string plan_name = ?;
  bool has_autocomplete_fast_mode = ?;
  bool allow_sticky_premium_models = ?;
  bool has_forge_access = ?;
  bool disable_code_snippet_telemetry = ?;
  bool allow_premium_command_models = ?;
  bool has_tab_to_jump = ?;
  int32 max_num_premium_chat_messages = ?;
  int32 max_num_chat_input_tokens = ?;
  int32 max_custom_chat_instruction_characters = ?;
  int32 max_num_pinned_context_items = ?;
  int64 max_local_index_size = ?;
  int32 max_unclaimed_sites = ?;
  int32 monthly_prompt_credits = ?;
  int32 monthly_flow_credits = ?;
  int32 monthly_flex_credit_purchase_amount = ?;
  bool is_teams = ?;
  bool is_enterprise = ?;
  bool can_buy_more_credits = ?;
}
```

**风控意义：** 服务端通过 `PlanInfo` 控制配额（prompt credits、flow credits、chat messages）。超出配额的请求会被服务端拒绝。配额追踪通过 `UsedPromptCredits` 和 `UsedFlowCredits` 字段在 User 对象中维护。

---

## seat_management_pb.User — 完整用户画像（30+ 字段）

```protobuf
message User {
  string api_key = ?;
  string name = ?;
  string email = ?;
  Timestamp signup_time = ?;
  Timestamp last_update_time = ?;
  string id = ?;
  string team_id = ?;
  TeamStatus team_status = ?;
  string username = ?;
  string preferred_time_zone = ?;
  bool public_profile_enabled = ?;
  string bio = ?;
  bool pro = ?;
  string profile_picture_uri = ?;
  bool disable_codeium = ?;           // 关键：可禁用服务
  string profile_picture_presigned_url = ?;
  string occupation_company = ?;
  string occupation_role = ?;
  int32 years_of_experience_min = ?;
  int32 years_of_experience_max = ?;
  bool newsletter = ?;
  bool disabled_telemetry = ?;
  string inbound_source = ?;
  string signup_stage = ?;
  bool used_trial = ?;
  Timestamp first_antigravity_use_time = ?;
  Timestamp antigravity_pro_trial_end_time = ?;
  int32 used_prompt_credits = ?;
  int32 used_flow_credits = ?;
  string referral_code = ?;
}
```

**关键风控字段：**
- `disable_codeium` — 服务端可直接禁用用户
- `first_antigravity_use_time` / `antigravity_pro_trial_end_time` — 试用期追踪
- `used_prompt_credits` / `used_flow_credits` — 配额消耗
- `disabled_telemetry` — 遥测开关（用户级）

---

## LoadCodeAssistResponse — 扩展字段

```protobuf
message LoadCodeAssistResponse {
  Tier current_tier = ?;
  repeated Tier allowed_tiers = ?;
  string cloudaicompanion_project = ?;   // 关键：项目绑定
  string project_validation_error = ?;
  repeated Tier ineligible_tiers = ?;
  bool gcp_managed = ?;
  string manage_subscription_uri = ?;
  string release_channel = ?;            // stable/daily/sandbox
  string upgrade_subscription_uri = ?;
  Tier g1_tier = ?;
  Tier paid_tier = ?;
}
```

> 当前 live 边界：2026-03-12 抓包里稳定出现的 top-level keys 只有 `allowedTiers / cloudaicompanionProject / currentTier / gcpManaged / paidTier / upgradeSubscriptionUri`。`release_channel / project_validation_error / g1_tier` 等应继续保留为 schema/扩展字段，不要写成当前必返字段。

---

## FetchUserInfoResponse — 用户上下文

```protobuf
message FetchUserInfoResponse {
  UserSettings user_settings = ?;
  repeated string user_tags = ?;    // 功能标签，用于服务端 A/B 测试
  string region_code = ?;           // 地理区域
}
```

`fetchUserInfo` 的当前 live 请求面更保守地应写成：
- `POST /v1internal:fetchUserInfo`
- 2026-03-12 样本请求体为 `{}`，不是 `{"project":"..."}` 
- headers 当前只稳定看到 `Authorization / User-Agent / Content-Type / Accept-Encoding`

历史 2026-03-06 startup-style 抓包里曾看到 `{"project":"..."}` 形态；因此这里应区分**历史 startup-style**与**当前 live 极简 control-plane**。

---

## CheckUrlDenylist — URL 黑名单系统

```protobuf
message CheckUrlDenylistRequest {
  string url = 1;
}

message CheckUrlDenylistResponse {
  bool is_denied = 1;
}
```

二进制中还有 `user_denylist` (protobuf tag: `bytes,3,rep,name=user_denylist`)，说明存在**用户级 URL 黑名单**。

---

## conversation_id — 对话追踪

二进制中发现 `antigravity.google/conversation_id` 字符串，这是 Google 对话级追踪的 key。与 `cascade_id` 配合使用：

```protobuf
// 多个 API 使用 cascade_id（protobuf tag: bytes,1,opt）
message SomeCascadeRequest {
  string cascade_id = 1;  // 非空验证
}
```

---

## FetchAvailableModelsResponse — 模型控制（当前 live 为 map 结构）

```protobuf
message FetchAvailableModelsResponse {
  map<string, ModelDetails> models = ?;
  string default_agent_model_id = ?;
  repeated AgentModelSort agent_model_sorts = ?;
  repeated string command_model_ids = ?;
  repeated string tab_model_ids = ?;
  repeated string image_generation_model_ids = ?;
  repeated string mquery_model_ids = ?;
  repeated string web_search_model_ids = ?;
  repeated string commit_message_model_ids = ?;
  map<string, DeprecatedModelMigration> deprecated_model_ids = ?;
}
```

---

## 代理检测系统 — 2API 致命风险

二进制内嵌完整的 `httpproxy` 包（`vendor/golang.org/x/net/http/httpproxy`），并有配置标志 `detect_proxy`：

```
// 配置标志
detect_proxyR
api_server_http_client_timeout_seconds

// httpproxy 包完整函数
httpproxy.FromEnvironment()          → 读取 HTTP_PROXY/HTTPS_PROXY/NO_PROXY 环境变量
httpproxy.Config.ProxyFunc()         → 返回代理判断函数
httpproxy.config.proxyForURL()       → 判断给定 URL 是否走代理
httpproxy.config.useProxy()          → 核心代理判断逻辑

// 日志
"Proxy server in go: %s"            → 检测到代理时记录
"refusing to use HTTP_PROXY value in CGI environment"
```

**风控意义：** Language Server 会检测和记录代理服务器。Google 后端的 `RequestMetadata.caller_ip` 和 `caller_network` 字段会记录实际来源 IP。

**关键风险：**
- 多用户共享同一代理 IP 会被关联
- 代理导致的网络特征（延迟模式、TLS 指纹）与直连不同
- `httpproxy.FromEnvironment()` 读取系统环境变量，如果 2API 设置了 `HTTP_PROXY` 环境变量，LS 会感知到

---

## cascade_id 全面分析 — 会话追踪核心

`cascade_id` 出现在**至少 11 个不同的 protobuf 消息**中，字段位置从 1 到 7：

```
field 1: CascadeId (bytes, opt) — 主请求标识，多数消息
field 2: CascadeId (bytes, opt) — 部分消息
field 3: CascadeId (bytes, opt) — 部分消息
field 4: CascadeId (bytes, opt)
field 5: CascadeId (bytes, opt)
field 6: CascadeId (bytes, opt)
field 7: CascadeId (bytes, opt, oneof) — 作为 oneof 选项

// 相关验证
"cascade_id is empty"       → 空值验证
"cascade_id is required"    → 必填验证

// 相关 ID
new_cascade_id (field 1)    → Cascade 重新分配
```

**关键发现：** `cascade_id` 还用于 BidiStream（双向流）和 ClientStream（客户端流）的请求消息中。这意味着每个 Cascade 会话（Agent 模式）都有一个唯一的 cascade_id，它贯穿所有相关的 RPC 调用。

---

## user_defined_cloudaicompanion_project — 项目来源追踪

```protobuf
// 在 RecordCodeAssistMetrics 或类似消息中
varint,4,opt,name=user_defined_cloudaicompanion_project  // bool
```

这个字段区分项目是由 `loadCodeAssist` 自动分配的还是用户手动配置的。Google 后端可以用此判断请求是否来自标准流程。

> 当前 live 位置：2026-03-12 抓包里，这个语义稳定出现在 `loadCodeAssist.allowedTiers[*].userDefinedCloudaicompanionProject`；未在 `streamGenerateContent` 或 `recordCodeAssistMetrics` 请求体里观察到同名字段。

---

## has_used_antigravity — 新风控字段

`GetUserStatus` 反汇编中确认了 `has_used_antigravity` 字段：
- 来自 `SeatManagement.GetUserStatus` 响应的 offset +0x9 (byte)
- 标识用户是否曾使用过 Antigravity IDE

**风控意义：** 如果此字段为 false 但用户正在发送 Antigravity 格式的请求，可能触发异常检测。

---

## enabled_credit_types — 配额类型控制

`Credits.CreditType` 枚举定义了不同的信用类型。`enabled_credit_types` 作为 schema 字段出现在 `v1internal.GenerateContentRequest` field 8。

> 当前 live 边界：2026-03-12 的 `streamGenerateContent` 请求体未观察到该字段，因此这里仅保留为 schema/内部能力说明，不再视作当前主链必发请求字段。

---

## Seat Management 协议

**结论：exa.seat_management_pb 是本地 Connect RPC 服务定义，LS 内部通过接口调用。**

```
extension.js ──Connect RPC──► language_server ──内部接口──► seatManagement
                 (本地)           GetUserStatus()        (可能 HTTP REST/gRPC 到 Google)
```

- `/exa.seat_management_pb.SeatManagementService/*` 路径是 Connect RPC 格式（本地）
- `GetUserStatus` 通过 `self.seatManagement` 接口 (vtable +0x28) 调用
- 聚合 3-4 个缓存响应：SeatManagement + LoadCodeAssist + 内部函数 + FetchUserInfo

**2API 建议：** 不需要直接调用 seat management。通过 LS 代理访问，或走 HTTP REST 仿照其他 CloudCode 端点模式。
