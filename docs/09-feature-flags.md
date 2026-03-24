# 功能开关与实验系统

## 基础架构

- Unleash proxy 运行在本地 language_server: `http://localhost:${port}/proxy/unleash`
- appName: `codeium-extension`
- 实验配置通过 `ListExperiments` 从后端拉取
- TTL 统一 5 分钟
- 上下文包含 `sessionId`, `disableTelemetry`, `userId(=apiKey)`

---

## 实验/功能标志完整列表（二进制提取）

**补全相关：**
- `COLLECT_EXAMPLE_COMPLETIONS` — 收集示例补全
- `COLLECT_ONBOARDING_EVENTS` — 收集引导事件
- `SUPERCOMPLETE_FILTER_REVERT` — 超级补全还原过滤
- `SUPERCOMPLETE_MAX_DELETIONS` — 超级补全最大删除数
- `SUPERCOMPLETE_FAST_DEBOUNCE` — 超级补全快速防抖
- `DISABLE_COMPLETIONS_CACHE` — 禁用补全缓存
- `DISABLE_SUPERCOMPLETE_PCW` — 禁用超级补全 PCW
- `TAB_TO_JUMP_ENABLED` — Tab 跳转功能
- `COMMAND_PROMPT_CACHE_CONFIG` — 命令提示缓存配置

**上下文相关：**
- `CONTEXT_FORCE_LOCAL_CONTEXT` — 强制本地上下文
- `CONTEXT_FOR_AUTOCOMPLETE` — 自动补全上下文
- `CONTEXT_FOR_CHAT` — 聊天上下文

**Cascade (Agent) 相关：**
- `CASCADE_ENFORCE_QUOTA` — **配额强制执行（风控关键）**
- `CASCADE_ENABLE_MCP_TOOLS` — 启用 MCP 工具
- `CASCADE_DEFAULT_MODEL_OVERRIDE` — 默认模型覆盖
- `CASCADE_AUTO_FIX_LINTS` — 自动修复 lint
- `CASCADE_ENABLE_PROXY_WEB_SERVER` — 启用代理 Web 服务器
- `CASCADE_GLOBAL_CONFIG_OVERRIDE` — 全局配置覆盖
- `CASCADE_MEMORY_CONFIG_OVERRIDE` — 内存配置覆盖
- `CASCADE_FREE_CONFIG_OVERRIDE` — 免费配置覆盖
- `CASCADE_PREMIUM_CONFIG_OVERRIDE` — 付费配置覆盖
- `CASCADE_RUN_EXTENSION_CODE_ONLY` — 仅运行扩展代码

**模型相关：**
- `MODEL_GOOGLE_GEMINI_2_5_PRO` — Gemini 2.5 Pro 模型
- `MODEL_CLAUDE_4_OPUS` — Claude 4 Opus 模型
- `MODEL_NOTIFICATIONS` — 模型通知
- `CASCADE_NEW_MODELS_NUX` / `CASCADE_NEW_WAVE_2_MODELS_NUX` — 新模型引导

**遥测相关：**
- `CM_MEMORY_TELEMETRY` — 内存遥测
- `LANGUAGE_SERVER_AUTO_RELOAD` — 语言服务器自动重载
- `USE_SPECIAL_EDIT_CODE_BLOCK` — 使用特殊编辑代码块
- `COLLAPSE_ASSISTANT_MESSAGES` — 折叠助手消息

`CASCADE_ENFORCE_QUOTA` 是直接影响配额风控的开关。

---

## Unleash 特性标志系统 — 完整配置

### InitializeUnleash (0x100a3a9e0)

使用 `sync.Once` 确保只初始化一次。核心参数：

| 参数 | 值 | 来源 |
|------|-----|------|
| URL | `https://antigravity-unleash.goog/api/` | 二进制字符串 0x10210b4f2 |
| API Key (prod) | `*:production.e44558998bfc35ea9584dc65858e4485fdaa5d7ef46903e0c67712d1` | 二进制字符串 0x10215f3d3 |
| API Key (dev) | `*:development.252d370cf3dda8a1e8e892c5df76594b9a3d0b4427cab3fde64d7c8b` | 二进制字符串 |
| AppName header | `unleash-appname` / `UNLEASH-APPNAME` | 二进制字符串 |
| Environment variable | `UNLEASH_URL` | 二进制字符串 0x101fe1948 |
| Authorization | `Authorization: *:production...` | 二进制字符串 |

### UnleashContext Proto (exa.codeium_common_pb.UnleashContext)

```protobuf
message UnleashContext {
  string user_id = 1;         // 用户 ID
  string session_id = 2;      // 会话 ID  
  map<string, string> properties = 3;  // 自定义属性
}
```

### GetUnleashContextFieldsResponse — 服务端动态上下文

后端返回的动态字段：

```protobuf
message GetUnleashContextFieldsResponse {
  int32 load_score = 1;       // 负载评分
  string country = 2;         // 国家代码
  string continent = 3;       // 大洲代码
  string time_zone = 4;       // 时区
}
```

**风控意义：** Unleash 系统根据 `load_score`、`country`、`continent`、`time_zone` 动态控制功能开关。后端通过 `GetUnleashContextFields` RPC 定期更新这些字段，用于 A/B 测试和区域限制。不正确的上下文可能导致功能被禁用或触发异常检测。

### handleUnleashProxy (0x10197b850) — 本地 Unleash 代理

`handleUnleashProxy` 把 `/proxy/unleash` 前缀下的请求转发到 `https://antigravity-unleash.goog/api/...`，统一注入 Authorization，并处理 CORS 与 `OPTIONS` 预检。

LS 是 Unleash 代理层，extension.js 不直接访问 Unleash 后端；Unleash API key 只存在于 Go 二进制中。

---

## UserSettings.DisableUnleash — 用户可控 Unleash 禁用

从 proto tag 确认：
```
DisableUnleash  protobuf:"varint,38,opt,name=disable_unleash,json=disableUnleash,proto3"
```

`UserSettings` 中 field 38 是 `disable_unleash` 布尔值。若用户将此设置为 true，Unleash 特性标志系统将被禁用。

---

## ExcludeUnleashBrowserEphemeralOptions

```
protobuf:"varint,6,opt,name=exclude_unleash_browser_ephemeral_options,json=excludeUnleashBrowserEphemeralOptions,proto3,oneof"
```

这是一个 oneof 字段（field 6），用于排除 Unleash 浏览器临时选项。

---

## extension.js 侧 Unleash 上下文创建

extension.js 中 Unleash 客户端初始化时传入的上下文：

```javascript
{ userId: apiKey, sessionId, properties: { ide, ideVersion, disableTelemetry } }
```

LS 侧通过 `UnleashContext` proto 传递相同语义的上下文（见上方 proto 定义）。

---

## Connect RPC 本地传输配置

extension.js → language_server 的本地 RPC 传输配置：

```javascript
createConnectTransport({
  baseUrl: `https://${address}`,
  useBinaryFormat: true,     // 二进制 protobuf
  httpVersion: "2",          // HTTP/2
  interceptors: [csrfInterceptor, urlRewriteInterceptor]
})
```

**风控意义：** 本地通信使用二进制 protobuf + HTTP/2，并经过 CSRF 和 URL 重写拦截器。

---

## OAuth Scope

```
https://www.googleapis.com/auth/experimentsandconfigs
```

此 OAuth scope 授权客户端访问 Google 的 A/B 实验和配置系统。这与 Unleash feature flags 配合，实现完整的实验控制。
