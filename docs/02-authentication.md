# 认证与 Token 管理

本文档从逆向工程报告中提取所有认证相关的内容，包括 OAuth 配置、AuthProvider 架构、Token 管理与变更检测、device_fingerprint 以及 OAuth scopes。

---

## 1. device_fingerprint（已确认）

### 生成逻辑（extension.js 源码还原）

```javascript
class MetadataProvider {
  installationId = this.getOrGenerateInstallationId();
  deviceFingerprint;

  static initialize(context) {
    instance.deviceFingerprint = instance.installationId;
  }

  getOrGenerateInstallationId() {
    const stored = ExtensionStorage.getStoredValue("codeium.installationId");
    if (typeof stored === "string") return stored;
    const id = uuid.v4();
    ExtensionStorage.setStoredValue("codeium.installationId", id);
    return id;
  }
}
```

**结论：** `device_fingerprint` 本质上就是 extension 侧的 `installationId`：一个首次安装生成、随后持久化复用的 UUID v4；它不是硬件指纹，也不是鼠标/输入设备指纹。

存储位置：VS Code ExtensionStorage，key = `"codeium.installationId"`。

**补充：** 当前静态未见 `IOHID` / `AppKit` / `AXUIElement` / `CGEvent` / `NSEvent` 这类本机输入设备采集链；`mouse` 相关命中主要落在 Cortex 浏览器自动化 schema（`AgentMousePositionSchema`、`CortexStepBrowserMouseDownSchema` 等）。

---

## 2. OAuth Client ID

| 用途 | Client ID |
|------|-----------|
| language_server 使用 | `884354919052-36trc1jjb3tguiac32ov6cod268c5blh` |
| 2API 当前错误使用 | `1071006060591-tmhssin2h21lcre235vtolojh4g403ep` |

Ghidra 确认 `GetOAuthToken()` (0x1014e26a0) 通过 `getOAuth2Config()` 获取配置，二进制中嵌入的 Client ID 为 `884354919052-...`。

---

## 3. AuthProvider 架构

三种 AuthProvider，`SetHTTPHeaders()` 全部为空实现：

| Provider | 用途 | SetHTTPHeaders |
|----------|------|----------------|
| ProductCodeAssistClientAuthProvider | IDE 产品版 | **空函数** (4 bytes) |
| StandaloneCodeAssistClientAuthProvider | 独立版 | **空函数** (4 bytes) |
| CLICodeAssistClientAuthProvider | CLI 版 | **空函数** (4 bytes) |

认证头通过 `GetTokenSource()` 获取 token，然后在 HTTP 请求框架层自动添加 `Authorization: Bearer` 头。

---

## 4. AuthProvider 完整接口（7 个方法）

ARM64 反汇编 + Go 符号分析确认 AuthProvider 接口有 7 个方法：

| 方法 | 说明 | SetHTTPHeaders 状态 |
|------|------|-------------------|
| `GetTokenSource()` | OAuth token 管理 | - |
| `GetCAICProject()` | 返回 cloudaicompanion_project | - |
| `GetHTTPClient()` | 返回 HTTP 客户端 | - |
| `GetUserAgentName()` | 返回 `"antigravity"` (11B, 硬编码) | - |
| `GetEndpointURL()` | 返回 API endpoint URL | - |
| `IsEval()` | 返回是否为评估模式 | - |
| `SetHTTPHeaders()` | **空操作 (4B return)** | 三个实现均为空 |

三种 AuthProvider 类型：`ProductCodeAssistClientAuthProvider`（IDE 产品版），`StandaloneCodeAssistClientAuthProvider`（独立版），`CLICodeAssistClientAuthProvider`（CLI 版）。

---

## 5. OAuth Scopes

### 5.1 experimentsandconfigs（A/B 实验）

```
https://www.googleapis.com/auth/experimentsandconfigs
```

此 OAuth scope 授权客户端访问 Google 的 A/B 实验和配置系统。这与 Unleash feature flags 配合，实现完整的实验控制。

### 5.2 userinfo.email 与 userinfo.profile（fetchPeopleInfo）

`fetchPeopleInfo` (0x1014f53c0) 使用的 OAuth scopes：

- `https://www.googleapis.com/auth/userinfo.email`
- `https://www.googleapis.com/auth/userinfo.profile`

---

## 6. GetOAuthToken — Token 获取含变更检测

`GetOAuthToken` (0x1014e26a0, 504B) 的完整流程：

1. 获取互斥锁 (`sync.Mutex.Lock`)
2. 调用 AuthProvider 的 token 获取方法
3. 检查返回的 `extraout_x2 & 1`（token 是否变更标志）
4. 如果 token 变更，调用 `onTokenChanged()` 刷新所有缓存
5. 通过 token 的 `.GetAccessToken()` 方法获取实际 access token
6. 释放锁（deferred）

**关键细节：** token 获取过程包含**变更检测**，一旦检测到 token 刷新，所有缓存同步失效。

---

## 7. onTokenChanged — Token 变更时全缓存刷新

`onTokenChanged` (0x1014e2600, 156B) 在 token 变更时被调用，执行 5 次 `ClearAndRefresh`：

```
ClearAndRefresh(client.cache[0x28])  // fetchAvailableModels
ClearAndRefresh(client.cache[0x20])  // fetchPeopleInfo
ClearAndRefresh(client.cache[0x18])  // fetchUserInfo
ClearAndRefresh(client.cache[0x30])  // fetchLoadCodeAssistResponse
ClearAndRefresh(client.cache[0x38])  // fetchAdminControls
```

**风控意义：** Token 变更时所有缓存立即失效并重新获取，确保服务端状态同步。2API 在切换 token 时也应重新执行 loadCodeAssist 握手。

---

## 8. savingTokenSource.Token — Token 管理与变更检测

`savingTokenSource.Token` (0x1014f38f0, 576B) 是 OAuth token 的核心管理函数。

```
savingTokenSource.Token(self) → (*oauth2.Token, error)

1. 调用底层 TokenSource.Token()
   → self.source.Token()（通过接口 vtable fun[0]）
   → 失败立即返回错误

2. 原子 CAS 获取互斥锁 (self+0x20)
   → casal w27, w5, [x4]  或  ldaxr/stlxr
   → 失败则 runtime.semacquire（阻塞等待）
   defer: 释放互斥锁

3. 比较新 token 与 savedToken (self+0x28):
   → if savedToken == nil → token 一定变更
   → if len(new) == len(saved) → runtime.memequal 比较内容
   → 相等 → 直接返回（跳过回调）

4. [token 变更] 调用 callback (self+0x10 接口):
   → self.callback.onTokenChanged(newToken)
   → 这触发 5 个缓存全部 ClearAndRefresh

5. 日志/保存:
   → 失败: "Failed to save refreshed token: %v" (0x1021019f8, 34B)
   → self.savedToken = newToken (写入 self+0x28)

6. 返回 (token, nil)
```

### savingTokenSource 结构体内存布局

```
offset 0x00: interface{TokenSource} — 底层 token 源 (itab + data, 16B)
offset 0x10: interface{callback}    — onTokenChanged 回调 (itab + data, 16B)
offset 0x20: sync.Mutex             — 保护 savedToken 的互斥锁
offset 0x28: *oauth2.Token          — 上次获取的 token（用于比较）
```

**2API 意义：** token 变更检测使用 `runtime.memequal` 精确比较 `AccessToken` 字符串内容。切换账号时 token 一定变更，触发 `onTokenChanged` → 5 缓存全刷新。

---

## 9. ID 生成算法（trace-id, request_id, user_prompt_id）

### 9.1 总览

| ID | 格式 | 长度 | 生成时机 | 生成方 |
|----|------|------|---------|--------|
| **x-cloudaicompanion-trace-id** (HTTP header) | 静态/错误路径可见 | - | 当前 1.20.5 live 样本未出现 | 静态 strings + error path |
| **request_id** (protobuf) | 当前 live 为 `<requestType>/<uuid>` 或 `<requestType>/<epoch_ms>/<trajectory_id>/<step>`；静态仍保留 `<normalized(string)>/...` builder 线索 | 36+ chars | 每个后端请求 | language_server / caller |
| **user_prompt_id** (protobuf) | schema 存在；当前 2026-03-12 live `streamGenerateContent` 未出现 | - | 未在当前 live 请求体中观察到 | extension.js / schema |
| **session_id** | FNV-1a 64-bit 十进制 | ~20 chars | 每个会话 | language_server |

**随机部分主要来自 `github.com/google/uuid` 或 `crypto/rand`（`session_id` 除外）；并非所有 `request_id` 都是裸 UUID。**

### 9.2 x-cloudaicompanion-trace-id

- **二进制证据：** UUID 格式字符串 `%08x-%04x-%04x-%04x-%012x`；`printDebugInfoFields` 格式化为 `" Trace: 0x%s"`（`0x` 是日志前缀，非头值）；`deserializeStreamResponse` 从响应头提取（27 字节头名）
- **当前 live 结论：** 2026-03-12 的核心/控制面抓包里**没有**观测到该请求头，因此它目前只能保留为静态/错误路径信号，不能再作为当前必发请求头

### 9.3 request_id

- **分布：** 12+ 消息类型使用 `GetRequestId`——v1internal.GenerateContentRequest(field 2), GenerateCodeRequest(field 2), CompleteCodeRequest(field 3), GenerateChatRequest(field 2) 等
- **静态偏移：** `(*GenerateContentRequest).GetProject` (`0x1014dbc70`) 读取 `[x0,#0x8]`，`(*GenerateContentRequest).GetRequestId` (`0x1014dbc90`) 读取 `[x0,#0x18]`
- **`request_type` 文本映射：** `map.init.0` (`0x1014e0450`) 的静态全表是 `1=chat, 2=context_check, 3=plan, 4=command, 5=agent, 6=eval, 8=mquery, 9=generate_commit_message, 10=checkpoint, 11=fastapply`；**但当前 1.20.5 live 只观察到 `agent / tab / tab_jump / checkpoint`**
- **枚举层补充：** `api_server_pb.ChatMessageRequestType` 的内部 enum 名与外层小写 wire 字符串并不完全同名，例如 `5=CASCADE` 对外层仍表现为 `agent`；因此不要把内部 enum 名机械等同为最终请求里的字符串值。
- **当前 live 基线：** 2026-03-12 抓到的 `streamGenerateContent` 请求里，前缀直接等于 `requestType`：
  - `agent/<epoch_ms>/<trajectory_id>/<step>`
  - `tab/<uuid>`
  - `tab_jump/<uuid>`
  - `checkpoint/<uuid>`
- `StreamGenerateContent` 直接把格式化后的结果写入外层 `v1internal.GenerateContentRequest.request_id`。静态主路径仍保留两段/四段/`image_gen/...` 这些 builder 线索，但**当前 faithful 2API 实现必须优先按 live 的 `requestType` 前缀生成**。
- 下面这些内容只保留为**静态 builder/internal 线索**，不要再拿来生成当前 1.20.5 live 的 `request_id` 首段：
  - `chat_model_name -> model_name` 归一化逻辑
  - `标准 chat` 的 `<normalized(model_string)>/...` 推导
  - `BYOM` / `video summarization` 的模型名前缀推导
- **image generation**：继续单列为 `GetImageGeneration` 内部自建的专用 `image_gen/...` 四段 builder，不并入 `StreamGenerateContent` 的文本流式 caller 面。
- `GetStreamingExternalChatCompletions.func1.4` 传下去的不是单个 helper 对象，而是一段额外 caller-stack 参数块；`getStreamingTextCompletion` 直接读取这段 stack-arg block，并继续喂给 `BuildGenerateContentRequest`。其中 `helper(+0x20/+0x28)` 来自 `fetchUserInfo` cache，属于旁路上下文字段。
- `+0x1c` 不是请求级 `model_id`，也不是简单的 `provider_source`。链路是：`HandleStreamingCommandRequest.request_source(+0x48) -> HandleCommandOrTab -> getCompletionsForCommandOrTab -> BuildCompletionsRequest -> ApiServerClient_.GetStreamingExternalChatCompletions.provider_source(+0x40) -> BYOM stack-arg block`。`request_source` 是上游语义位，`provider_source` 是下游承载位。
- 这条分流现在也已经有硬 switch：`PLAN(7)->COMMAND_PLAN(7)`、`SUPERCOMPLETE(10)->SUPERCOMPLETE(6)`、`FAST_APPLY(12)->FAST_APPLY(9)`、`TERMINAL(13)->COMMAND_TERMINAL(10)`、`TAB_JUMP(14)->TAB_JUMP(11)`、`CASCADE_CHAT(16)->SUPERCOMPLETE(6)`；其余 fallback 会先构造 `CommandIntentInfo`，再按 `selection` 是否为空在 `COMMAND_GENERATE(4)` / `COMMAND_EDIT(5)` 间二选一。
- `DAT_108eb3ec8` 也应只保留为 **`BuildGenerateContentRequest` 的 builder-internal action-label 表**；它与 `ProviderSource` 键空间高度重叠，但不是一一同名映射。相对地，当前 BYOM 路径由于会把 extra stack-arg block 的 `+0x50/+0x58` 清成 `0/0`，因此并不会真正命中 `browser_subagent/knowledge_subagent` 那张表。
- extension telemetry 与 feature flags 对应出 `request_source` 的产品入口语义：`supercomplete / tab jump / cascade(agent) / terminal / command / plan / fast apply`。这属于产品语义层交叉证据，不是 Go 二进制内的原始写点闭环。
- 抓包中的模型配置槽位也按相同产品入口分开：`CHAT_MODEL_CONFIG`、`cascade-input-model-config`、`USE_SUPERCOMPLETE_MODEL`、`CHAT_MODEL_CONFIG.context_check_model_name` 分别对应聊天、Cascade(agent)、Supercomplete、上下文检查。
- 本机 `Antigravity` exthost 日志与抓包共同表明：`tab / tab-jump / supercomplete / cascade(agent) / chat` 已各自落到不同模型入口。
- 上游扩展包本体已命中真实 outbound builder：`/Applications/Antigravity.app/Contents/Resources/app/out/jetskiAgent/main.js` 直接存在 `t.handleStreamingCommand(Ft, mt)`，其中 `Ft` 组装 `{ document, metadata, editorOptions, requestSource }`。`request_source` 已在仓外 extension 调用层显式装入 `HandleStreamingCommandRequest`；剩余缺口只在 `Le.requestSource` 更上游的 UI/状态赋值源。
- 进一步看内置扩展 `/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/dist/extension.js`，当前已经能直接看到四类显式写点，并能落到具体方法：
  - `DefaultEditorCommandSession.getCommandStream(...)` → `CommandRequestSource.DEFAULT`，携带 `selectionStartLine / selectionEndLine / commandText / requestedModelId`
  - `TerminalCommandManager.getCommandStream(...)` → `CommandRequestSource.TERMINAL`，携带 `terminalCommandData / requestedModelId / parentCompletionId`
  - `SupercompleteProvider._getSupercompleteItems(...)` → `CommandRequestSource.SUPERCOMPLETE`，携带 `diagnostics / supercompleteTriggerCondition / ignoreSupercompleteDebounce`
  - `TabJumpProvider._getTabJumpItems(...)` → `CommandRequestSource.TAB_JUMP`，携带 `diagnostics / supercompleteTriggerCondition / ignoreSupercompleteDebounce`
- `SUPERCOMPLETE` 还不是单一路径：`CompletionProvider.getCompletion(...)` 在 Unleash flag **`USE_TOOL_CALL_PROVIDER`** 命中时，会提前转到 `ToolCallProvider.provideToolCalls(...)`；而 `ToolCallProvider.providerToolCallsInternal(...)` 里同样会构造 `requestSource = SUPERCOMPLETE` 的 `HandleStreamingCommandRequest`。
- 对主扩展包 `dist/extension.js` 再做一轮赋值形态检查后，当前 `requestSource:` 总计 **5** 处，且全部对应上述 `DEFAULT / TERMINAL / SUPERCOMPLETE / SUPERCOMPLETE / TAB_JUMP` 五个枚举字面量；同一 bundle 内对 `.requestSource=`、`[\"requestSource\"]=`、`['requestSource']=` 的搜索结果则都是 **0**。因此在扩展主包这一层，`requestSource` 目前更稳地应理解成各 request builder 写死的入口标签，而不是后续再被别的状态对象动态覆写。
- 但 `ToolCallProvider` 的返回形态和普通 `SupercompleteProvider` 并不相同：它会从流式响应 `trajectory.steps[*].codeAction.actionSpec.command.replacementChunks` 里抽出替换块，依次用 `attemptReplace(...)` 叠成一串 `actionSpecs`，再缓存成 `actionSequenceCache`（上限 **25**，按 `completionId` 键控）。后续 `findValidAction()` 只有在当前编辑器文本仍等于该 action 的 `prereq.startText` 时才会命中；命中后再由 `targetContentToCompletion(...)` 把 `finalContent` 转回可显示 completion。
- `targetContentToCompletion(...)` 当前还有一条明确分叉：若最终 diff 离当前行太远（到首尾未改动区的最近距离 **>4 行**），它会直接构造 `TAB_JUMP`；否则才返回 `SUPERCOMPLETE`。因此 `ToolCallProvider` 虽然请求侧标签仍是 `requestSource=SUPERCOMPLETE`，但返回到 completion 树时，**既可能产出 `SUPERCOMPLETE`，也可能直接产出 `TAB_JUMP`**。
- `ToolCallProvider` 还有两条关键运行语义：其一，`providerToolCallsInternal(...)` 在真正发起 `handleStreamingCommand(...)` 之前，会先用 `findValidCompletion(...)` 检查本地 `actionSequenceCache`，命中则**直接本地返回**，不再等待网络；其二，流式阶段的 `handleResponse(..., finalized=false, ...)` 会先把 `replacementChunks` 的最后一块临时去掉，只缓存“当前已稳定”的前缀动作序列，等最终响应到达后再用 `handleResponse(..., finalized=true, ...)` 回写完整序列。因此这条线本质上是**流式 tool-call → 本地 action sequence 增量收敛 → 后续本地预命中**。
- 接受路径上的分叉现在也已清楚：如果 `ToolCallProvider` 最终返回的是 `SUPERCOMPLETE`，则仍走 `acceptCustomCompletion() -> supercompleteProvider.accept(...) -> toolCallProvider.incrementIfExists(completionId)`，也就是接受后把同一 `completionId` 的 action 序列推进到下一步；若最终返回的是 `TAB_JUMP`，则只走 `tabJumpProvider.accept(...)`，不会推进 `actionSequenceCache.currentIndex`。因此“多步续播”只适用于 `ToolCallProvider -> SUPERCOMPLETE` 这一支，不适用于它分叉出来的 `TAB_JUMP`。
- 因而当前更稳的说法是：扩展侧先决定用户落到 **command / terminal / supercomplete / tab-jump** 哪条入口链，再由对应 builder 把 `requestSource` 常量写进去；`requestSource` 本身更像入口标签，而不是独立的中心业务开关。
- 但 inline completion 这支还要再收紧一层：真正做分流的不是更外层 UI，而是 `VscodeCompletionProvider -> CompletionProvider.getCompletion(...)`。这颗调度器会先根据 `textChanged` 选 `SUPERCOMPLETE` 的默认 `supercompleteTriggerCondition`，再按 flag/state 决定是**直接短路到 `ToolCallProvider.provideToolCalls(...)`**，还是并行拉起 `supercomplete / tab-jump / quick-action` 三支 promise 并做 fast-result race；因此这里更像**同一 completion 树内部的请求编排**，不是上游组件先选定单一子链。
- 其中 `DEFAULT / TERMINAL` 现在也能直接对应到用户交互链：前者来自 command popup 的 `handleSubmitInstruction`，后者来自 terminal popup 的 `TERMINAL_COMMAND_OPEN -> createCommandPopup -> onDidSubmitInstruction`。`SUPERCOMPLETE / TAB_JUMP` 则属于 completion provider 路径，而不是通用聊天入口。
- `DEFAULT / TERMINAL` 这两条链当前还多了一层“不是动态传参”的证据：`CommandManager.createSession(...) -> DefaultEditorCommandSession.create(...) -> handleSubmitInstruction(...) -> CommandManager.getCommandStream(...)` 这条重建链里，session state 只保留 `popupState / diffZoneState`，没有单独保存 `requestSource`；`TERMINAL` 这边也只额外保留 `prevPendingCompletionId`。因此这两条路径上的 `requestSource` 当前更稳地应理解成**由具体 manager 的 `getCommandStream(...)` 方法隐式决定**，而不是从 popup/session 状态对象里读出来。
- 这两条交互链与 manifest 也已能对上：`DEFAULT` 对应 `antigravity.prioritized.command.open`，`TERMINAL` 对应 `antigravity.prioritized.terminalCommand.open`；两者默认都绑 `ctrl+i / cmd+i`，但分别受 `editorTextFocus` 与 `terminalFocus` 的 `when` 条件约束。
- 后续动作也已固定：`DEFAULT` 走 `antigravity.command.accept / antigravity.command.reject`，`TERMINAL` 走 `antigravity.terminalCommand.run / accept / reject`。因此这两条线现在不仅有 request builder，也有可直接触发的用户命令面。
- `DEFAULT` 还存在一条明确的编辑器 UI 入口：`InlineToolbarManager.showSelectionNudge()` 会在选区旁显示 `Edit` 按钮，而这个按钮直接调用 `COMMAND_OPEN`；同一打开链还会记 `COMMAND_BOX_OPENED`。因此普通 command 路径当前既可由快捷键触发，也可由选区 nudge 的 `Edit` 按钮触发。
- 这条命令面还是启动即注册的：扩展 activation 流程里当前已能看到 `new CommandManager(e)`、`new TerminalCommandManager(e)`，随后马上执行 `InlineToolbarManager.getInstance().showSelectionNudge()`。因此 `DEFAULT / TERMINAL` 现在更像启动期就固定挂上的核心编辑交互，而不是后加的旁路功能。
- `SUPERCOMPLETE / TAB_JUMP` 这两支也不是懒加载：activation 流程里当前会先 `const r = new VscodeCompletionProvider`，再用 `registerInlineCompletionItemProvider({pattern:"**"}, r)` 挂到编辑器；而这颗 provider 的构造函数里会一次性创建 `SupercompleteProvider / TabJumpProvider / ToolCallProvider / CompletionTriggerStateManager`。因此这三条 completion 请求链当前应视作**同一启动期 completion 树**，而不是彼此独立的后置模块。
- 再往上一层看，`SUPERCOMPLETE / TAB_JUMP` 的最上游触发源不是某颗单独的 UI 枚举位，而是 **VS Code inline suggestion 生命周期**：`VscodeCompletionProvider` 既作为 `registerInlineCompletionItemProvider({pattern:"**"}, r)` 的 provider 被动接收编辑器请求，也会在 `onDidChangeTextEditorSelection`、`onDidChangeActiveTextEditor` 时主动执行 `editor.action.inlineSuggest.trigger`。随后 `provideInlineCompletionItemsInternal(...)` 会先过 `scminput / ignored-file / snooze / 非单点选区` 这组前置 gating，再从 `CompletionTriggerStateManager.checkAndUpdate(...)` 取出 `docUpdateState`，最后才进入 `_provideInlineCompletionItems(...) -> getCompletion(...)` 去编排 `supercomplete / tab-jump / quick-action / tool-call` 候选。因此这条线当前更稳地应理解成：**编辑器 inline-trigger + 短期触发状态** 共同决定了 completion 分流，而不是更上游组件直接写入一个 requestSource 数字。
- `_provideInlineCompletionItems(...)` 的决策顺序现在也已可直接写成：先对已显示的 `SUPERCOMPLETE / QUICK_ACTION` 走 `checkRetention(...)`；然后在 `!textChanged && AnnoyanceManager.checkRestriction() == BLOCK_NAVIGATION_RENDERS` 时直接中止；若进入 `getCompletion(...)`，则会先后做 `quick-action 10ms race`、`supercomplete 10ms race`、`tab-jump 10ms race`，之后再 `await supercomplete`，最后回补 `tab-jump / quick-action`。因此这里不是模糊的“并行候选”，而是一套明确的 **保留 -> 反打扰 -> 首帧竞速 -> 完整回补** 决策链。
- 调度参数本身的实际行为也已可直接写出：`CompletionProvider.getCompletion(...)` 会先统一做一段 debounce——若 `TabPreferences.getAutocompleteSpeed() == AutocompleteSpeed.SLOW`，则固定等待 **1500ms**；否则取 Unleash `SUPERCOMPLETE_FAST_DEBOUNCE`，缺省 **50ms**。这段等待前会先 `this.abortController.abort()`，所以新请求会直接取消旧的非 predictive completion 轮次。
- `quick-action` 之所以能在这组 `10ms` race 里抢前，当前静态原因也很明确：`QuickActionProvider.getQuickActions(...)` 完全走**本地诊断/修复建议**路径，不依赖 `handleStreamingCommand`。它只在 `ENABLE_QUICK_ACTIONS` 开启且 `TabPreferences.getDisableTabToImport()` 未禁用时生效，然后本地读取 `languages.getDiagnosticsWithFixes(...)`，仅接受 `DiagnosticSeverity.Error` 且 fix 标题命中 whitelist regex 的项。因此这条分支本质上是**本地 code-action 扫描**，天然比需要走语言服务流的 `SUPERCOMPLETE / TAB_JUMP` 更容易在 10ms 窗口里先返回。
- `quick-action` 的渲染层也有一条单独边界：它当前并没有自己的独立 widget，而是复用 `showTabToJumpWidget(...) / hideTabToJumpWidget()` 这套展示壳，只是内容改成 `line + title`。因此在前端显示面上，`QUICK_ACTION` 与 `TAB_JUMP` 当前共享一套轻量提示 UI。
- `SupercompleteProvider.documentCache` 这颗本地缓存也已能直接落名：只缓存 **文本长度 ≤ 20000** 的 `{uri,text}` 快照，容量上限 **14**，按字符串全等命中。它当前主要用于把 supercomplete 本体与 converted autocomplete 的 **revert** 情况直接过滤掉，而不是作为请求体字段发给后端。
- 这组阈值当前也已能直接写出默认值：`AnnoyanceManager` 默认为 `maxNavigationRenders=7`、`inlinePreventionThresholdMs=20000`、`inlinePreventionMaxIntentionalRejections=2`、`inlinePreventionMaxAutoRejections=4`，并都允许被 Unleash 变体覆盖。当前逻辑是：导航渲染数达到上限时返回 `BLOCK_NAVIGATION_RENDERS`；20 秒窗口内 intentional rejection 达 `2` 次或 auto rejection 达 `4` 次时返回 `BLOCK_INLINE_RENDERS`。
- `checkRetention(...)` 本身也分成两档：`SUPERCOMPLETE` 只在 `cursorMovedChar` 时继续保留，且要求当前行仍落在 `min(range.start.line, originalLine)-2 .. max(range.end.line, originalLine)+2` 的 inclusive 窗口里，同时 `numValidActionsSinceRender < COMPLETIONS_MAX_VALID_ACTIONS_BEFORE_DISMISS`（默认 `5`）；`QUICK_ACTION` 则要求 `Math.abs(action.line - current.line) <= 3` 且同样受 `COMPLETIONS_MAX_VALID_ACTIONS_BEFORE_DISMISS`（默认 `5`）约束。当前未见对 `TAB_JUMP` 的对称 `checkRetention(...)` 调用。
- `SupercompleteProvider` 自身 cache 规则也已能直接写出：开启 `COMPLETION_SPEED_SUPERCOMPLETE_CACHE` 后，cache 只保留 **45s** 内条目，容量上限 **8**；命中时会把条目按新时间戳重新插回。`TAB_JUMP_EDIT` 在排序上有额外优先级：`compareCacheEntries(...)` 会把它排在普通条目前面，而 `updateCache(...)` 在溢出时若刚被挤掉的是 `TAB_JUMP_EDIT`，且距当前不足 **500ms**，还会尝试把它覆盖回队首普通条目。当前因此更稳地应把 `TAB_JUMP_EDIT` 看成一种**短时高优先级 cache 形态**。
- `checkCache(...)` 里真正用于 triggerId 命中的几何条件是另一颗更严的 `supercompleteStillInRange(...)`：它要求当前光标行 **严格满足** `line > min(range.start.line, originalLine)-2` 且 `line < max(range.end.line, originalLine)+2`；在整数行号上等价于只保留 `min-1 .. max+1` 这段。与上面的 `checkRetention(...)` 相比，triggerId 命中窗口更窄。
- `shouldRetainSupercompleteRender(...)` 的文本条件也已可直接写成：必须先满足 `response.characterDiff != nil` 且 `supercompleteStillInRange(...)`；若当前文档文本仍等于 `originalText`，则直接保留。否则会要求 `originalText -> currentText` 是**纯新增、无删除**的编辑，再进一步要求 `currentText -> finalText` 不能删除或覆盖这些用户新增字符。当前更稳的解释是：cache 保留只允许“用户继续追加输入，但模型结果不去踩掉这段新增内容”的场景。
- `SUPERCOMPLETE -> AUTOCOMPLETE` 的兼容分支现在也已补实：`convertSupercompleteToAutocomplete(...)` 只在 `finalText` **以前缀包住当前文档光标前文本、以后缀包住光标后文本** 且中间新增片段非纯空白时，才直接产出一条 `InlineCompletionItem`。除此之外，流中还存在 `midStreamSupercompleteToAutocomplete(...)` / `improvedMidStreamSupercompleteToAutocomplete(...)`：它们会在 `characterDiff` 扫描到光标位置后、若下一段是 `INSERT`，就截取首个可接受的插入前缀，提前生成 `AUTOCOMPLETE`。因此当前最稳的说法是：扩展会把一部分 supercomplete 结果**降格成 autocomplete 形态**，既用于 cache 命中兼容，也用于流中抢先渲染。
- 这两条 mid-stream 路径之间也已有明确代差：旧版 `midStreamSupercompleteToAutocomplete(...)` 基本只要求“光标正好落在一段 `UNCHANGED` 上，且下一段是 `INSERT`”，然后取**首行插入文本**；改进版 `improvedMidStreamSupercompleteToAutocomplete(...)` 会先合并相邻同类 `characterDiff`，再要求前置 `UNCHANGED` 上下文，并把输出扩大到“首段插入 + 换行后连续缩进空白”的更长前缀，同时显式拒绝纯空白结果。因此 improved 版更像**带上下文门槛的多行前缀提取器**。
- 这两颗 feature flag 的真实行为现在也已清楚：`MID_STREAM_AUTOCOMPLETE_IMPROVEMENTS_KILL_SWITCH` 名称虽然像“开启改进”，但当前实现是 **开启时走旧版** `midStreamSupercompleteToAutocomplete(...)`，关闭时才走 `improvedMidStreamSupercompleteToAutocomplete(...)`。`SUPERCOMPLETE_DONT_FILTER_MID_STREAMED` 则只在 `gotMidStreamAutocomplete==true` 时生效：若开启，它会让最终 `createSupercompleteCompletionFromResponse(...)` **忽略 `filterReason` 拦截**；若关闭，则最终 supercomplete 仍可能因 `filterReason` 被过滤，即使中途已经产出过 mid-stream autocomplete。
- `TAB_JUMP` 这支还有一层明确 gating：`TabPreferences.getTabToJump()`、feature flag `TAB_JUMP_ENABLED` 与 snooze 状态都会在扩展侧先拦掉请求。相对地，`SUPERCOMPLETE` 会按 feature flag 决定是否再附带 `clipboardEntry` / `intellisenseSuggestions`。
- 这两颗输入特征的作用域现在也已收死：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 打开时，把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；并在 `SUPERCOMPLETE_USE_INTELLISENSE` 打开时，把 `selectedCompletionInfo / intellisenseSuggestions` 编成 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前未见 `ToolCallProvider.providerToolCallsInternal(...)` 对称写入，因此它们不应再泛化成所有 `SUPERCOMPLETE` 请求共有的输入面。
- 还要区分一个容易混淆的点：`_provideInlineCompletionItems(...)` 顶部在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 开启时，还会先做一次 `ClipboardReader.readClipboard()`；但这一步只是**预热/刷新剪贴板状态**，真正写进请求体的仍是后面 `SupercompleteProvider._getSupercompleteItems(...)` 里的 `clipboardEntry`。
- 这两颗输入特征的作用域现在也已收死：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 打开时，把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；并在 `SUPERCOMPLETE_USE_INTELLISENSE` 打开时，把 `selectedCompletionInfo / intellisenseSuggestions` 编成 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前未见 `ToolCallProvider.providerToolCallsInternal(...)` 对称写入，因此它们不应再泛化成所有 `SUPERCOMPLETE` 请求共有的输入面。
- 还要区分一个容易混淆的点：`_provideInlineCompletionItems(...)` 顶部在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 开启时，还会先做一次 `ClipboardReader.readClipboard()`；但这一步只是**预热/刷新剪贴板状态**，真正写进请求体的仍是后面 `SupercompleteProvider._getSupercompleteItems(...)` 里的 `clipboardEntry`。
- 这两颗输入特征的作用域现在也已收死：只有 `SupercompleteProvider._getSupercompleteItems(...)` 会在 `IMPLICIT_TRAJECTORY_USE_CLIPBOARD` 打开时，把 `ClipboardReader.getRecentClipboardEntry()` 写进 `HandleStreamingCommandRequest.clipboardEntry`；并在 `SUPERCOMPLETE_USE_INTELLISENSE` 打开时，把 `selectedCompletionInfo / intellisenseSuggestions` 编成 `HandleStreamingCommandRequest.intellisenseSuggestions`。当前未见 `ToolCallProvider.providerToolCallsInternal(...)` 写入这两颗字段，因此它们不应再泛化成所有 `SUPERCOMPLETE` 请求共有的输入面。
- `supercompleteTriggerCondition` 在扩展侧也已有可直接抄写的赋值规则：`CompletionProvider.getCompletion(...)` 会按 `textChanged` 在 `TYPING / CURSOR_LINE_NAVIGATION` 之间为 `SUPERCOMPLETE` 选默认触发源；而 `TAB_JUMP` 只有在 `TAB_JUMP_ON_ACCEPT_ONLY` 未拦截时，才会通过 `TabJumpProvider.getTabJumpItems(..., AUTOCOMPLETE_ACCEPT, ...)` 发起。若该 flag 开启且没有已接受 completion，则 tab-jump 会被前置拦下；只有后续被 supercomplete cache 吸收时，才会再改写成 `TAB_JUMP_EDIT`。
- 这里还能补成更精确的条件：`TAB_JUMP` 当前会在下列任一情况直接跳过请求——`TAB_JUMP_ON_ACCEPT_ONLY` 开启且 `acceptedCompletion === NONE`、`acceptedCompletion === TAB_JUMP`、或 `!isCompletionAllowed(TAB_JUMP)`。相对地，普通 `SUPERCOMPLETE` 只有在 `textChanged && acceptedCompletion === NONE && SUPERCOMPLETE_DISABLE_TYPING_CACHE` 时才会禁用 typing-cache。
- `SupercompleteTriggerCondition` 的全表当前也已可直接读成：`UNSPECIFIED(0) / AUTOCOMPLETE_ACCEPT(1) / CURSOR_LINE_NAVIGATION(2) / TYPING(3) / FORCED(4) / TAB_JUMP_ACCEPT(5) / SUPERCOMPLETE_ACCEPT(6) / TAB_JUMP_PREDICTIVE(7) / AUTOCOMPLETE_PREDICTIVE(8) / SUPERCOMPLETE_PREDICTIVE(9) / TAB_JUMP_EDIT(10)`。这说明它不只覆盖用户显式触发，还覆盖扩展内部的预测性二次请求。
- 这组条件背后的状态机也已补出来：扩展侧有一颗 `CompletionTriggerStateManager`，负责维护 `acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`。`checkAndUpdate(...)` 会先把这些值打包成 `docUpdateState` 返回给 `CompletionProvider.getCompletion(...)`，随后立刻调用 `update()` 把内部状态重置。因此这些字段当前应理解成**扩展内短期触发状态**，不是独立的出站请求字段。
- 其中 `acceptedCompletion` 的枚举字面量当前已直接可见：`none / autocomplete / supercomplete / tabJump / quickAction`。`originalTriggerId` 只在 tab-jump 结果对象上显式保留，并会在用户接受 tab-jump 后继续传给 `markCompletionAccepted(TAB_JUMP, triggerId, originalTriggerId)`；因此它现在更像“tab-jump 来源于哪次上游 completion”的前端追踪位。
- `predictiveTrigger(...)` 也给出了另一层过滤语义：当当前候选是 `AUTOCOMPLETE / SUPERCOMPLETE / TAB_JUMP` 时，扩展会继续发起相应的 `*_PREDICTIVE` 请求；而若当前候选是 `TAB_JUMP`，则会在 `COMPLETION_SPEED_BLOCK_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE`、`COMPLETION_SPEED_BLOCK_TYPING_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE`、`COMPLETION_SPEED_BLOCK_NAVIGATION_TAB_JUMP_ON_PREDICTIVE_SUPERCOMPLETE` 这些 flag 命中且预测性 `SUPERCOMPLETE` 未返回时，直接把本次 tab-jump 过滤掉。因此 `TAB_JUMP` 不仅受请求前 gating 影响，还受**预测性 supercomplete 反压制**。
- 这条 completion 决策链在前端还有一套 **dev-only 可视化状态**：`TabStatusProvider` 只在 `hasDevExtension()` 时创建状态栏项，状态文本当前只有 `Tab - Idle / Tab $(sync~spin) / Tab - Showing {type} / Tab - No completion` 四档；`CompletionDetailedViewProvider` 则维护 `documentInfo / completionType / completionInfo / triggerId / filteredCompletions`，其中 `filteredCompletions` 最多保留 **10** 条，并通过 `DEV_UPDATE_TAB_DETAILED_VIEW` 把过滤原因或详细视图送到调试面板。因此这套 UI 状态当前更像**内部调试镜像**，不是正式出站协议的一部分。
- `CompletionDetailedViewProvider.generateDetailedView()` 的展示面也已可直接落名：它当前对 `QUICK_ACTION` 只展示 `line / title / diagnosticName`；对 `SUPERCOMPLETE / TAB_JUMP` 则会分别拆出 `request`、`response`、diff、filterReason 以及 request-side 的 `requestedModelId / requestSource / selection` 等字段；对 `AUTOCOMPLETE` 还会额外区分 `Converted autocomplete` 与 `Midstream autocomplete`。因此这颗 provider 现在更像**completion 决策树的调试快照生成器**。
- 接受/反馈路径也已彻底拆开：`AUTOCOMPLETE` 的显式接受当前只走 `acceptedLastCompletion(...) -> markCompletionAccepted(AUTOCOMPLETE) -> AUTOCOMPLETE_ACCEPTED`，未见对语言服务的 accept feedback 直写；`SUPERCOMPLETE` 与 `TAB_JUMP` 则都会在 `acceptCustomCompletion()` 里先经 `resetAllAndProvideFeedback(..., isAccepted=true)` 走 provider feedback，再分别进入 `supercompleteProvider.accept(...)` / `tabJumpProvider.accept(...)`；`QUICK_ACTION` 则只做本地 `accept()` 与 `QUICK_ACTION_ACCEPTED` 埋点，当前未见对应的语言服务 feedback。当前更稳的解释是：三类 completion 的**接受遥测与语言服务反馈面并不对称**。
- 接受/反馈路径也已彻底拆开：`AUTOCOMPLETE` 的显式接受当前只走 `acceptedLastCompletion(...) -> markCompletionAccepted(AUTOCOMPLETE) -> AUTOCOMPLETE_ACCEPTED`，未见对语言服务的“accept feedback”直写；`SUPERCOMPLETE` 与 `TAB_JUMP` 则都会在 `acceptCustomCompletion()` 里先经 `resetAllAndProvideFeedback(..., isAccepted=true)` 走 provider feedback，再分别进入 `supercompleteProvider.accept(...)` / `tabJumpProvider.accept(...)`；`QUICK_ACTION` 则只做本地 `accept()` 与 `QUICK_ACTION_ACCEPTED` 埋点，当前未见对应的语言服务 feedback。当前更稳的解释是：三类 completion 的**接受遥测与语言服务反馈面并不对称**。
- `request_source` 还多了一层共享前端证据：`out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都存在同形态的 `handleStreamingCommand(Ft)` 包装，且 `Ft` 都先组入 `{ document, metadata, editorOptions, requestSource }`。因此这颗字段已经不是某个单独窗口私有协议，而是共享前端语言服务上下文接口的一部分。
- 但 `chat.js` 里也能直接看到一条并行 UI action 总线：`OpenConversationPicker` 当前映射到命令 `antigravity.openConversationPicker`（manifest 默认快捷键 `ctrl+shift+a` / `cmd+shift+a`），并标成 `DetectedByAntigravityIdeRunByChatClient`。这类动作走的是 `sendActionToChatPanel(...)`，不是 `HandleStreamingCommandRequest.requestSource`；因此扩展侧至少已能区分 **语言服务请求链** 与 **chat-panel action 链**。
- 这条 `chat-panel action` 链在前端本地还会直接改 UI 状态：`chat.js` 里当前已能看到 `startNewConversation`、`pollMcpServerStates`、`updateStateForCascadeFilesWithInIdeDiffs` 等 action handler，以及处理 `setCascadeId` 的会话 reducer。因此它不只是一个“旁路 RPC”，而是前端本地状态机的一部分。
- `explainAndFixProblem` 也已能落成具体 action 链：`chat.js` 里会先把 payload 解成 item 列表，再按 `explainAndFixInCurrentConversation` 与当前 `cascadeId` 决定是否先清会话并强制 `cascadeIdOverride=\"\"`；随后统一进入 `_e/sendMessage`，而这条函数会组装 `{ metadata, cascadeId, items, media, artifactComments, fileDiffComments, cascadeConfig, clientType, agentScriptItem }`，必要时先 `startCascade()` 再真正送出消息。因此这类“解释/修复”动作当前更像 **chat action -> cascade conversation** 链，而不是 `requestSource` 请求链。
- 这条 conversation 配置链还能再补一层：`chat.js` 里当前存在 `cascadeConfigProvider`（局部函数 `wTe`），会根据 `cascadeModelConfigData`、`customModelsState`、`requestedModel`、`conversationalPlannerMode`、`planningModeEnabled`、`cascadeMixinType` 等前端状态生成 `activeConfig = Be`，然后由 `_e/sendMessage` 以 `cascadeConfig: Be` 带入消息请求。因此当前 `plan / planner / custom-model override` 这组前端语义，更稳地属于 **cascadeConfigProvider -> sendMessage** 链，而不是 `requestSource` 链。
- `planningModeEnabled` 这颗值本身也已能落到 UI：`chat.js` 里有一颗 `Planning / Fast` 下拉（`zwe`），会把 `"Planning"` 映成 `fz.ON`、`"Fast"` 映成 `fz.OFF`。发送消息时，又会把它作为 `planning_mode_enabled: "true" / "false"` 带进 `CASCADE_MESSAGE_SENT` 埋点。因此这条语义当前属于前端 conversation 配置链，而不是 `requestSource` 枚举链。
- 同时，前端还单独暴露了 `Mixin` 选择器（`tTe()`）：当前可选 `conversational / google / custom` 三档，并通过 `setCascadeMixinType / setCustomAgentConfigPath` 驱动 `cascadeMixinTypeProvider / customAgentConfigPathProvider`。只有切到 `custom` 时才会去拉取 `getAllCustomAgentConfigs()`。因此 `planner mode` 与 `mixin/custom agent config` 在前端是两颗分离的 conversation 配置状态。
- 在组件树里，这两条状态也已经分开：输入框组件（`tFe / rFe / mot / kFe`）直接消费 `planningMode / setPlanningMode / currentModelConfig`，而 `tTe()` 单独负责 `Mixin` / `custom-agent-config` 选择。因此当前它们不是一颗共享 UI 状态。
- 从本机应用包的计数也能再补一条边界：`out/media/chat.js` 与 `app/out/jetskiAgent/main.js` 当前都只出现 2 处 `handleStreamingCommand` 和 1 处 `requestSource:`，而 `dist/extension.js` 则有 5 处对应显式构造位。这支持把前两者理解成**共享前端上下文接口层**，把后者理解成**真正的显式 request builder 主包**。
- 进一步看字段面也同样支持这条边界：`chat.js / jetskiAgent` 当前没有命中 `commandText: / requestedModelId: / selectionStartLine: / terminalCommandData:` 这些显式构造字段；它们只保留 `.requestSource` 读取和 `requestSource:` 透传。因此这两层当前更像**拿到已组好的参数对象再转发**，而不是自己决定 `requestSource` 的值。
- 再补一条 consumer 级负证据：`chat.js / jetskiAgent` 里当前各自只命中 1 处 `handleStreamingCommand:` Provider 导出与 1 处 wrapper 内部 `t.handleStreamingCommand(...)` 调用，**没有**命中 `e8()/nf()` 解构或 `e8().handleStreamingCommand(...)` 直调。因此当前能看到的 shared frontend `handleStreamingCommand` 更像**暴露给别层使用的上下文接口**，而不是本层内继续构造 `requestSource` 的终端调用点。
- 这条负证据在两份 bundle 上还是对称的：`chat.js` 与 `jetskiAgent/main.js` 当前都落成同样的计数模式——`handleStreamingCommand=2`、`requestSourceRead=1`、`requestSourceWrite=1`、`directConsumer=0`。因此当前更稳的说法是：两者都只是共享接口层的同构封装，不是各自再往上延伸出独立的 `requestSource` 赋值逻辑。
- AST 级搜索也支持这条判断：两份 bundle 当前都**零命中**从 `e8()/nf()` 解构 `handleStreamingCommand` 的本地 consumer，以及 `e8().handleStreamingCommand(...)` / `nf().handleStreamingCommand(...)` 直调。因此这层现在更像“把接口暴露给别处”，而不是本层自己继续构造最终请求对象。
- 相对地，`CASCADE_CHAT` 当前在扩展侧走的是 `SendUserCascadeMessageRequest` 独立 RPC，而不是 `HandleStreamingCommandRequest.requestSource`；`PLAN / FAST_APPLY` 在现有扩展 bundle 里也还没命中同级显式写点。
- 这条 `CASCADE_CHAT` 分叉在扩展侧也已可见具体形状：`SendUserCascadeMessageRequest` 会附带 `cascadeConfig.plannerConfig.planModel = 1008`，并可带 `requestedModel(model|alias)` 与 `plannerTypeConfig.conversational.agenticMode`。因此它更像单独的 conversational/cascade RPC，不应再和 `HandleStreamingCommandRequest.requestSource` 混写。
- 结合上面的 `explainAndFixProblem -> sendMessage` 链，当前更稳的边界是：`CASCADE_CHAT / explain-and-fix / FAST_APPLY` 这一组前端动作，更像走 **chat-panel action + cascade conversation** 家族，而不是 `HandleStreamingCommandRequest.requestSource` 家族。
- completion 这条线也有同向负证据：`CompletionTriggerStateManager.checkAndUpdate(...)` 当前产出的 `docUpdateState` 只稳定携带 `textChanged / cursorMovedLine / cursorMovedChar / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`，没有 `requestSource`。因此 `SUPERCOMPLETE / TAB_JUMP` 这边当前更稳地应理解成：**先由 trigger-state 把请求送进 completion 树，再由具体 provider 方法把 `requestSource` 常量写进请求体**。
- completion 这条线也有同向负证据：`CompletionTriggerStateManager.checkAndUpdate(...)` 当前产出的 `docUpdateState` 只稳定携带 `textChanged / cursorMovedLine / cursorMovedChar / acceptedCompletion / lastAcceptedTriggerId / lastAcceptedOriginalTriggerId`，没有 `requestSource`。因此 `SUPERCOMPLETE / TAB_JUMP` 这边当前更稳地应理解成：**先由 trigger-state 把请求送进 completion 树，再由具体 provider 方法把 `requestSource` 常量写进请求体**。
- 对当前 `antigravity2api` 仓库本体的源码扫描也补了一条边界：`request_source / CommandRequestSource / HandleStreamingCommandRequest / SUPERCOMPLETE_REQUEST_* / COMMAND_ACCEPTED / TAB_JUMP_* / WS_CASCADE_BAR_* / WS_TERMINAL_INTEGRATION_FORCE_EXIT` 在现有 `go/ts/js/py` 源里都是 **零命中**。因此这颗 `request_source(+0x48)` 的原始写点，当前更像位于仓外的 extension / 上游客户端，而不是本仓库内还藏着一段未对齐代码。
- 这条链当前剩余的真正缺口已经不是控制流，而是上游产品语义：`request_source(+0x48)` 的**原始写点**很可能不在当前 Go 版 `language_server_macos_arm` 内，而在 extension / 更上游调用端。
- **关键纠偏：** `getStreamingTextCompletion-range1` 里的 UUID 生成发生在 `StreamGenerateContent(...)` 之后，因此它不再算请求侧 `request_id` 证据，而是**发送后流式 delta 处理**的一部分。
- `range1` 当前只稳定落在 `GetChatMessage.func3` 与 `GetStreamingExternalChatCompletions.func1.4` 两条 caller 下；它处理的也不是根层 response id，而是**流式 `ChatToolCall` 增量**。当前最稳的说法是：`range1` 会先读 `Part_FunctionCall.FunctionCall.Id` 作为 `ChatToolCall.id`，为空时再生成 UUID fallback；`FunctionCall.Name` 直接进入 `ChatToolCall.name`，`FunctionCall.PartialArgs[*].Delta.string_value` 则只负责 `arguments_json` 增量。
- 从产品家族命名面再补一层：标准 chat 这一支同时出现 `GetChatMessage / RecordChatPanelSession / SendActionToChatPanel`；而 BYOM 这支更贴近 `HandleStreamingCommand / SendUserCascadeMessage / SmartFocusConversation / ShowConversationPicker`。因此当前更稳的产品语义解释是：前者更像**聊天面板/对话消息**路径，后者更像**命令/Cascade(Agent)** 路径。
- 这条 chat 侧在扩展主包里的显式发送面仍比命令侧更“薄”：当前在 `dist/extension.js` 里，`SendUserCascadeMessageRequestSchema` 与 `client.sendUserCascadeMessage(...)`、`client.handleStreamingCommand(...)` 都有稳定命中，但 `GetChatMessage` 目前只稳定命中到 `GetChatMessageRequestSchema` / `RecordChatPanelSessionRequestSchema` 这类 schema 字面量，没有看到与之对称的 `.client.getChatMessage(...)` 字符串级显式调用点。当前更稳的解释是：**标准 chat 更像经由 chat-panel / shared frontend 封装间接下沉，而不是在扩展主包里以和 command/cascade 同级的显式 builder 形态出现。**
- 进一步看 shared frontend 暴露给 UI 的上下文对象，当前稳定出现的是 `getConversation(...)`、`getCascadeTrajectory(...)`、`streamAgentStateUpdates(...)`、`sendUserCascadeMessage(...)`、`handleStreamingCommand(...)`；其中 `chat.js` / `jetskiAgent` 都有 `client.getConversation(...)` 与 `getCascadeTrajectory(...)` 的 wrapper，但仍没有对称的 `client.getChatMessage(...)` 暴露。当前更稳的产品语义解释因此是：**标准 chat UI 这一支在前端已经被抽象成“conversation / trajectory / state-updates”层，而 `GetChatMessage` 更像这层之下的 lower-level 流式 transport。**
- `thinking_signature` 这条链在 `range1` 上也已经闭环：`Part.thought_signature` 先进入 `CompletionDelta.delta_signature`，再由 `GetChatMessage.func1` 适配到 `GetChatMessageResponse.delta_signature`；完整 function-call 分支会额外下沉一份到 `ChatToolCall.thinking_signature`。
- `GetChatMessage.func3` 的 caller 面也已收死：进入 `getStreamingTextCompletion -> range1` 的是 `api_server_pb.GetChatMessageRequest` 的字段投影，不是隐藏的 delta / response 容器；相对地，`newPartFromFunctionCall` 只构造 `Part.FunctionCall` oneof，当前未见 request 侧回写 `thought_signature`。
- **注意：** `requestIDInterceptor` 是本地 Connect RPC（ext→LS）的请求 ID 注入器，不是 Google 后端请求的 ID 生成器

> **勘误收口**：`request_id` 既不是“总是纯 UUID v4”，也不是“已静态确认统一走 `agent-<uuid>`”。当前请求侧主路径只保留三类：`<normalized(string)>/<uuid>`、高置信度的 `<normalized(string)>/<epoch_ms>/<string>/<int32>`、以及独立的 `image_gen/...`。此前从 `range1` 提取出的“纯 UUID”现已确认只是**发送后流式 `ChatToolCall.id` fallback**，不再算请求侧 `request_id` 证据。

### 9.4 user_prompt_id

- **位置：** v1internal.GenerateContentRequest field 5
- **来源：** extension.js（`uuid.v4()` 或 `crypto.randomUUID()`），通过 LS 透传到 Google 后端

### 9.5 trace_id (protobuf) vs x-cloudaicompanion-trace-id (HTTP header)

| 维度 | HTTP header trace-id | Protobuf trace_id |
|------|---------------------|-------------------|
| 范围 | 静态/错误路径候选 | 遥测/指标 protobuf 消息 |
| 用途 | 请求-响应关联 | 跨服务指标关联 |
| 消息类型 | N/A | InlineCompletionOffered(4), InlineCompletionAccepted(2), ConversationOffered(6) 等 |

**当前 live 结论：** 2026-03-12 中可稳定复用的是 **SSE body 返回的 16 位 hex `traceId`**，随后被 `recordCodeAssistMetrics.conversationOffered.traceId` 复用；不要再默认用 UUID 请求头来解释当前主链。

- `GetChatMessage.func1` 当前会把 `CompletionDelta.trace_id(+0x88/+0x90)` 直接复制到 `GetChatMessageResponse.trace_id(+0xb0/+0xb8)`；相对地，`GetChatMessage.func2` 只处理 `x-goog-sherlog-Link`，写入 `GetChatMessageResponse.sherlog_link(+0xa0/+0xa8)`，当前没有第二条 header 回填 `trace_id` 或 `provider_assigned_message_id` 的支路。
- `provider_assigned_message_id(+0xf8)` 分两条路径理解。**标准 chat** 这边，remote `GetChatMessage.func1` 字段复制只到 `response_model(+0xe8)`，`func2` 只写 `sherlog_link(+0xa0/+0xa8)`；local `getChatMessageLocal.func1.1` 也只是按同一形状重建 `GetChatMessageResponse`，后半段最多复制到 `citation_metadata / trace_id / stop_message / consumed_credits / response_model`，未见 `+0xf8` 的显式 store。
- 标准 chat 的 source 边界已经收死：`GetChatMessage.func1` 与 `getChatMessageLocal.func1.1` 共用 `DAT_10822bbe0` 判别表；已知特例只有 `sendUsageDelta -> DAT_10822bbe0[key=0] = *ModelUsageStats` 的 usage-only 封套，其余普通分支都按扩展后的 `codeium_common_pb.CompletionDelta` 解包。`CompletionDelta` getter 到 `GetResponseModel(+0xc0)` 为止，没有 `GetProviderAssignedMessageId`。结论是：**标准 chat remote/local 的主 source 本体最多到 `response_model`，不包含 `provider_assigned_message_id`。**
- `CodeAssistClient.GetChatMessage` 外层只起 `func1/func2/func3` 三条子支路；`getChatMessageLocal.func1` 只起 `func1.1/func1.2` 两条子支路。标准 chat 没有第四条 success adapter。
- `deserializeStreamResponse` 在 **2xx 成功路径** 只把 `response.Body + Header` 包成 `bufio.Scanner`/header wrapper 返回给上游，不会在这一层分配或解码 `GetChatMessageResponse` / `CompletionDelta` / 其它 protobuf 消息对象。标准 chat 不存在“成功流一进来就在底层直接补写 `provider_assigned_message_id`”的隐藏 producer。
- **tab-model** 的 `getChatMessageTabModel.func1` 成功支路是 `protojson.Unmarshal(v1internal.TabChatResponse)` 后先直接 `chansend1(TabChatResponse.response)`，随后才按 `delta_tool_calls` 做 fan-out。服务端若在 `response` 里带 `provider_assigned_message_id`，该字段会先随完整 `GetChatMessageResponse` 被隐式带入。
- 后续按 `delta_tool_calls` 拆出的 synthetic 子帧，是重新 `runtime_newobject(GetChatMessageResponse)` 构造的窄子集消息，只稳定复制 `message_id / 单个 delta_tool_calls / latency / trace_id`，最后一帧再补 `delta_text / stop_reason / usage`；这些子帧未见 `+0xf8` store。tab-model 上 `provider_assigned_message_id` 的剩余可能性只保留在第一条完整 `TabChatResponse.response` 上。
- tab-model 的这条隐式路径对应 JSON key `providerAssignedMessageId`：proto 字段名是 `provider_assigned_message_id = 24`，`protojson` 默认使用 lowerCamelCase。

### 9.6 2API 实现

```go
// 当前 live 更接近：
// 1. requestId 前缀直接使用 requestType
// 2. 不再默认给核心/控制面注入 x-cloudaicompanion-trace-id
// 3. metrics traceId 取自 SSE 返回的 traceId，并在后续上报中复用
requestID := buildRequestIDFromRequestType(reqType, trajectoryID, stepIndex)
// protobuf 中: GenerateContentRequest.RequestId = requestID
```
