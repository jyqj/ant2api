# Cascade 状态机深挖（2026-03-12）

## 范围

本文件集中回答 6 个目标：

1. `traj.NewTrajectory`
2. `UserImplicitTrajectoryWrapper.AddOrUpdateCascadeStep`
3. `UserImplicitTrajectoryManager.StreamReactiveUpdates`
4. `language_server.(*Server).GetCascadeTrajectory`
5. `GetCascadeTrajectoryGeneratorMetadata`
6. 前端 `startCascade / sendMessage / sendUserCascadeMessage`

证据来源分三层：

- **A. 2026-03-12 live 抓包**
  - `tools/captures/capture_20260312_105745.json`
  - `tools/captures/capture_20260312_112453.json`
- **B. 仓内逆向文档**
  - `docs/04-protobuf-schemas.md`
  - `docs/08-rpc-endpoints.md`
  - `docs/12-function-analysis.md`
  - `docs/02-authentication.md`
  - `capture-insights-20260312.md`
- **C. Ghidra 辅助脚本 / 提取结果**
  - `tools/AGRound336ScanWritesF8.java`
  - `tools/AGRound337DecompileF8Candidates.java`
  - `tools/AGRound353ScanSourceReadUses.java`
  - `tools/AGRound354ScanSourceComparisons.java`
  - `extraction_results.txt`
  - `header_extraction_results.txt`

结论优先级：

- live 抓包 > 结构级反编译 > 枚举/字符串级反编译

## 总体结论

内部 cascade 不是“一条 `requestType=agent` 请求”。

它更像四层结构：

1. **前端 conversation / cascadeConfig 层**
2. **`ImplicitTrajectory` 实时状态层**
3. **`Trajectory` granular 明细层**
4. **模型/HTTP 层**
   - `streamGenerateContent(agent/checkpoint)`
   - `recordTrajectoryAnalytics`

对前端而言，用户看的主对象不是 `GetChatMessageResponse`，而是：

- `getConversation(...)`
- `getCascadeTrajectory(...)`
- `streamAgentStateUpdates(...)`
- `sendUserCascadeMessage(...)`
- `handleStreamingCommand(...)`

因此 `streamGenerateContent` 只是 cascade 状态机中的一个下游副产物，而不是全部。

## 一、`traj.NewTrajectory`

### 已确定事实

- `traj.NewTrajectory (0x101503990)` 会连续调用 **两次** `googleuuid/uuid.NewRandom`。
- 第一段 UUID 进入 `traj.(*Trajectory).ToProto` 里标成 `trajectory_id` 的那组字段。
- 第二段 UUID 进入 `UserImplicitTrajectoryWrapper.CascadeID()`，并进一步作为 `saveTrajectory` 的 saver key。

### 结构解释

这意味着构造阶段就已经分裂出两条 ID：

- **内部 granular/reactive ID**：`trajectory_id`
- **持久化 / 会话级 ID**：`cascade_id`

它们不是后期某个转换步骤“拆出来”的，而是从 `NewTrajectory` 起就并行存在。

### 对 2API 的影响

如果只模拟 HTTP 主链，不必完整复刻这两条 ID。

但如果要继续逼近真实 cascade 生命周期，必须接受：

- `trajectory_id != cascade_id`
- `GetUserTrajectory` request 里的那颗 `trajectory_id` 更接近 persisted id / `cascade_id`
- reactive update / internal typed state 里的 `id` 更接近内部 `trajectory_id`

## 二、`UserImplicitTrajectoryWrapper.AddOrUpdateCascadeStep`

### 已确定事实

- `AddOrUpdateCascadeStep (0x10150c7f0)` 会先读取：
  - `step.metadata.source(+0x38)`
- 若满足：
  - `source == USER_EXPLICIT(4)`
  - 且 `step.type != 0xe`
  - 则提前返回
- 否则执行：
  - `*(step.metadata + 0xf8) = 1`

### 字段语义

`step.metadata + 0xf8` 现在已能直接落到：

- `CortexStepMetadata.cortex_request_source`

其中：

- `1 = CORTEX_REQUEST_SOURCE_CASCADE`

因此这条函数的语义是：

- **对既有 step metadata 后置补写 `cortex_request_source = CASCADE(1)`**

这说明：

- `cortex_request_source` 不是 constructor 初始化字段
- 它更像 wrapper/merge 阶段追加的“这步已经纳入 cascade 轨迹”的标签

### 重要边界

- `step.type == 0xe` 当前仍未在公开 `CortexStepType` descriptor 中露名
- 只能保守写成“未公开的内部/遗留 step type”

### 状态机意义

这条函数像是从“原始 step”到“被 implicit trajectory 正式接纳的 cascade step”的桥。

也就是说：

- `Step` 本体可以先存在
- 被 `AddOrUpdateCascadeStep` 处理后，才带上 `CASCADE(1)` 标签进入 cascade 轨迹语义

## 三、`UserImplicitTrajectoryManager.StreamReactiveUpdates`

### 已确定事实

- 前端真正订阅到的用户轨迹流，不是 typed `StreamAgentStateUpdatesResponse`
- 而是：
  - `LanguageServerService.StreamUserTrajectoryReactiveUpdates`
  - `reactive_component_pb.StreamReactiveUpdatesRequest/Response`
  - 外层是 generic diff stream
- 这条 generic diff 流底下承载的 state 类型，高置信是：
  - `jetski_cortex_pb.ImplicitTrajectory`

### `id` 的语义

`StreamReactiveUpdatesRequest.id` 当前最强静态解释是：

- **wrapped `traj.Trajectory` 的内部 `trajectory_id`**

不是：

- scope key
- persisted saver key

### 状态机意义

前端看到的“会话正在跑、有哪些 step、是否有 pending step、是否需要刷新 UI”，大概率来自：

- `ImplicitTrajectory` reactive state

而不是每次都重新拉整条 `Trajectory`。

因此：

- `ImplicitTrajectory` = 运行时实时态
- `Trajectory` = granular/持久化态

## 四、`language_server.(*Server).GetCascadeTrajectory`

### 已确定事实

`GetCascadeTrajectory` 当前 descriptor/文档边界已能落成：

- request: `{ cascade_id=1, verbosity=2 }`
- response: `trajectory / status / num_total_steps / num_total_generator_metadata`

### 结构解释

这条接口更像：

- **按 `cascade_id` 取某条 cascade 会话的 typed 轨迹视图**

它和下面几条接口分工不同：

- `GetUserTrajectory`
  - 更偏 persisted/granular proto 取回
- `StreamUserTrajectoryReactiveUpdates`
  - 更偏实时 diff
- `GetAllCascadeTrajectories`
  - 更偏 summaries 列表

### 当前缺口

仓内没有它的 live HTTP 抓包。

所以目前能说的是：

- schema / service 面已经很稳
- 但它是否对应 extension 内部某条常驻 UI 拉取链，仍需更多动态证据

## 五、`GetCascadeTrajectoryGeneratorMetadata`

### 已确定事实

这条 typed 拉取链已经能直接落成：

- request:
  - `cascade_id=1`
  - `generator_metadata_offset=2`
  - `include_messages=3`
- response:
  - `generator_metadata=1 (*cortex_pb.CortexStepGeneratorMetadata)`

### 意义

它说明前端/IDE 不只是被动等 reactive diff。

还可以按 offset 拉取：

- `CortexStepGeneratorMetadata`

而 `CortexStepGeneratorMetadata` 下又挂：

- `chat_model`
- `planner_config`
- `execution_id`

其中 `chat_model` 下继续挂：

- `ChatStartMetadata`

也就是说：

- `ChatStartMetadata` 的消费路径，不只有 `recordTrajectoryAnalytics`
- 前端内部还有一条更 typed、更局部的“按 generator metadata offset 拉取”通道

## 六、前端 `startCascade / sendMessage / sendUserCascadeMessage`

### 已确定事实

`chat.js` 这条 conversation 家族链已经相当清楚：

- `explainAndFixProblem` 会先整理 `items`
- 若当前已有 `cascadeId` 且不复用当前会话，则先清会话并强制 `cascadeIdOverride=""`
- 最终统一进入 `_e/sendMessage`

`sendMessage` 会组装：

- `metadata`
- `cascadeId`
- `items`
- `media`
- `artifactComments`
- `fileDiffComments`
- `cascadeConfig`
- `clientType`
- `agentScriptItem`

必要时先：

- `startCascade()`

拿到新的：

- `cascadeId`

然后再真正：

- `sendUserCascadeMessage(...)`

### 前端配置链

`cascadeConfigProvider` 会根据前端状态生成 `activeConfig`，其输入包括：

- `requestedModel`
- `planningModeEnabled`
- `conversationalPlannerMode`
- `cascadeMixinType`
- `customModelsState`
- `cascadeModelConfigData`

所以：

- **planner / fast**
- **mixin / custom agent config**

都属于 conversation 配置链，不属于底层 `requestSource` 枚举链。

### 结构结论

当前更稳的前端状态机是：

`UI action`
-> `startCascade?`
-> `sendMessage(cascadeConfig, items, comments, media...)`
-> `sendUserCascadeMessage`
-> `conversation / trajectory / state-updates`

而不是：

`UI action`
-> 直接构造 `streamGenerateContent`

## 七、和 2026-03-12 抓包对齐后的动态状态机

## 1. `agent requestId.step` 的真实语义

这是本轮最关键的新结论：

- **`agent/<epoch>/<trajectory_id>/<step>` 里的 `step`，不是 user input step**
- 它高置信对应的是：
  - **那轮 `PLANNER_RESPONSE` 的 `stepIndex`**

动态对位如下：

- `agent/.../4` -> `PLANNER_RESPONSE.stepIndex = 4`
- `agent/.../8` -> `PLANNER_RESPONSE.stepIndex = 8`
- `agent/.../11` -> `PLANNER_RESPONSE.stepIndex = 11`
- `agent/.../21` -> `PLANNER_RESPONSE.stepIndex = 21`
- `agent/.../24` -> `PLANNER_RESPONSE.stepIndex = 24`
- `agent/.../32` -> `PLANNER_RESPONSE.stepIndex = 32`
- `agent/.../38` -> `PLANNER_RESPONSE.stepIndex = 38`

这解释了为什么 step 不是线性 `0,1,2...`。

## 2. `recordTrajectoryAnalytics` 的增量语义

抓包里的：

- `startStepIndex`
- `startGeneratorMetadataIndex`

本质上是 append offset。

例子：

- 首包：无 `startStepIndex`
- 第二包：`startStepIndex=6`
- 第三包：`startStepIndex=9`
- 第四包：`startStepIndex=22`

`startGeneratorMetadataIndex` 同理：

- 首包：无
- 第二包：`1`
- 第三包：`2`
- 第四包：`5`

说明它不是“全量重发”，而是：

- **对既有 trajectory 的增量快照**

## 3. `executionId` 与多轮 generator invocation

单个 `executionId` 可以覆盖多轮模型调用。

最明显的是 `capture_20260312_112453.json` 里的：

- `executionId = 2f4d4f92-...`
  - `numGeneratorInvocations = 3`
  - 覆盖 step `9..21`
- `executionId = 1b2e15a2-...`
  - `numGeneratorInvocations = 4`
  - 覆盖 step `22..44`

这说明：

- 一个 user-level execution 内可以包含多次 agent 生成
- 每次生成又各自产生一段 `metadataIndex`

## 4. step 模式

首轮简单对话：

- `USER_INPUT`
- `CONVERSATION_HISTORY`
- `KNOWLEDGE_ARTIFACTS`
- `EPHEMERAL_MESSAGE`
- `PLANNER_RESPONSE`
- `CHECKPOINT(intentOnly=true)`

后续普通 agent 轮次常见模式：

- `USER_INPUT`
- `EPHEMERAL_MESSAGE`
- `PLANNER_RESPONSE`

较重的 planning 执行会扩展出：

- `LIST_DIRECTORY`
- `VIEW_FILE`
- `RUN_COMMAND`
- `TASK_BOUNDARY`
- `CHECKPOINT`

## 5. checkpoint 有两类

### A. 轻量 checkpoint

抓包里最早的 checkpoint step 只有：

- `intentOnly = true`

更像：

- 先占位
- 或简化意图锚点

### B. 富 checkpoint

后期长会话里的 checkpoint step 会带：

- `checkpointIndex`
- `includedStepIndexEnd`
- `codeChangeSummary`
- `sessionSummary`
- `userIntent`
- `userRequests`
- `conversationLogUris`

更像：

- 长会话压缩/摘要节点
- 后续恢复/继续会话的结构化锚点

## 6. `recordTrajectoryAnalytics` 是事后镜像，不是源状态

它非常接近真实 runtime 状态，但不是源。

更准确地说：

- `ImplicitTrajectory` / `Trajectory` 是源状态
- `recordTrajectoryAnalytics` 是对这些状态的事后镜像与遥测投影

## 八、六个目标合起来之后的完整状态机

当前最稳的总图是：

1. 前端根据 UI action 和 `cascadeConfigProvider` 组装 conversation 配置
2. `startCascade()` 产出或切换 `cascadeId`
3. `sendMessage()` / `sendUserCascadeMessage()` 把 message items、media、comments、cascadeConfig 送进 conversation 层
4. conversation 层驱动 `ImplicitTrajectory`
5. `UserImplicitTrajectoryWrapper.AddOrUpdateCascadeStep` 给 step 打 `CORTEX_REQUEST_SOURCE_CASCADE`
6. `UserImplicitTrajectoryManager.StreamReactiveUpdates` 把 `ImplicitTrajectory` 增量 diff 推给前端
7. 需要详细 generator/chat start 信息时，再按 `GetCascadeTrajectoryGeneratorMetadata(offset)` typed 拉取
8. granular 生成真正的 `Trajectory`
9. 某轮模型调用需要落地时，发 `streamGenerateContent(agent/<...>/<trajectory_id>/<planner_response_step>)`
10. 某些阶段再插入 `checkpoint` 请求（通常是 `gemini-2.5-flash-lite`）
11. 运行期状态最终再由 `recordTrajectoryAnalytics` 做事后镜像上报

## 九、对 2API / Claude Code 的直接意义

### 已经足够稳定可用的部分

- 只模拟 HTTP 主链，足以跑 Claude Code
- `requestId` 作用域应该按 session 维持，而不是 auth 全局
- `agent requestId.step` 不应理解成“第几次消息”，而应理解成“对应 planner_response 的 step index”

### 可以继续逼近但不必强求的部分

- `trajectory_id / cascade_id` 双轨建模
- checkpoint 富摘要节点
- `GetCascadeTrajectoryGeneratorMetadata` 风格的 offset 拉取

### 当前仍无法高置信闭环的部分

- `step.type == 0xe` 的真实名字
- 前端如何在发送请求前精确预测下一轮 `planner_response.stepIndex`
- checkpoint 何时只发 `intentOnly`，何时生成富摘要
- `GetCascadeTrajectory` 的 live runtime 细节（目前是 schema/静态强、抓包弱）

## 十、最稳的工程结论

如果目标是把 Claude Code 转到当前 2API 里稳定使用：

- 主链已经足够
- requestId 生命周期应该继续按 **execution session** 收口
- 不需要为了“完整像 Antigravity”去复刻整套 `ImplicitTrajectory` reactive state

但如果目标升级为“尽量逼近真实 cascade”：

下一步最值得做的不是再改 HTTP，而是实现内部抽象：

- `execution_session_id -> cascade scope`
- `cascade scope -> trajectory_id`
- `trajectory_id -> planner_response_step index`

也就是先模拟 **本地 cascade 状态机**，再让 HTTP 主链只是它的外发层。

## 附录 A：2026-03-12 反编译 Round 388

本轮重新对当前安装二进制做了 **真实 symbol 地址** 对齐后的 headless Ghidra 反编译。结论比上一轮更严谨：

- 上一轮文档里部分地址属于旧基线；这轮以 `/tmp/go_symbols.txt` 为准重新对齐。
- 目标脚本：`tools/AGRound388CascadeStepChain.java`
- 输出文件：`/tmp/ghidra_round388_cascade_step_chain.txt`

### 当前 binary 中确认到的真实地址

- `traj.NewTrajectory` = `0x10163c620`
- `traj.(*Trajectory).ToProto` = `0x10163ccd0`
- `implicit.(*UserImplicitTrajectoryManager).GetUserTrajectoryKeyToIdMap` = `0x10163ef60`
- `implicit.(*UserImplicitTrajectoryManager).StreamReactiveUpdates` = `0x10163f130`
- `implicit.(*UserImplicitTrajectoryManager).saveTrajectory` = `0x101640140`
- `implicit.(*UserImplicitTrajectoryManager).GetTrajectoryById` = `0x1016405b0`
- `implicit.(*UserImplicitTrajectoryWrapper).initReactiveState` = `0x1016423e0`
- `implicit.(*UserImplicitTrajectoryWrapper).TrajectoryID` = `0x101644b80`
- `implicit.(*UserImplicitTrajectoryWrapper).CascadeID` = `0x101644cf0`
- `implicit.(*UserImplicitTrajectoryWrapper).AddOrUpdateCascadeStep` = `0x101645340`
- `codeassistclient.(*CodeAssistClient).GetChatMessage.func3` = `0x1014c7480`
- `codeassistclient.(*CodeAssistClient).getStreamingTextCompletion` = `0x1014c8290`
- `codeassistclient.BuildGenerateContentRequest` = `0x1014cb280`
- `codeassistclient.(*CodeAssistClient).StreamGenerateContent` = `0x1014cc2c0`
- `language_server.(*Server).GetCascadeTrajectory` = `0x101af0ea0`
- `language_server.(*Server).GetCascadeTrajectoryGeneratorMetadata` = `0x101af1730`
- `language_server.(*Server).GetUserTrajectory` = `0x101afb070`
- `language_server.(*Server).GetUserTrajectoryDescriptions` = `0x101afb410`
- `language_server.(*Server).StreamUserTrajectoryReactiveUpdates` = `0x101afb860`

### 本轮新增静态确认

#### 1. `AddOrUpdateCascadeStep` 的写点是实锤，不是猜测

这轮反编译直接看到：

- 先取 `step.metadata.source(+0x38)`
- 若 `source == USER_EXPLICIT(4)` 且 `step.type != 0xe`，提前返回
- 否则执行：
  - `*(step.metadata + 0xf8) = 1`

因此 `cortex_request_source = CASCADE(1)` 的 patch-up 写点已经是函数级闭环，不是间接推断。

#### 2. `GetChatMessage.func3` 的确把 request 上下文整体打包后交给 `getStreamingTextCompletion`

这轮反编译直接看到：

- `GetChatMessage.func3` 会把来自 request 对象的一整组字段搬进栈上
- 其中包含：
  - `trajectoryReference` 相关槽位（来自 `+0x98/+0xa0/+0xa8` 一带）
  - `chat model / config / prompt` 相关字段
- 随后统一调用 `getStreamingTextCompletion(...)`

因此：

- `requestId` 的四段信息不是在 `GetChatMessage.func3` 里直接格式化
- 它是经过 `getStreamingTextCompletion -> BuildGenerateContentRequest -> StreamGenerateContent` 这条链继续下沉

#### 3. `getStreamingTextCompletion` 内部确实显式处理 `planner_response`

这轮反编译里能直接看到它构造多类 step-like/part-like 中间对象，并显式出现：

- `0x14`
- `0x17`
- `0x0e`
- `0x0b`

结合前文已有枚举对齐：

- `0x14 = planner_response`
- `0x17 = view_file_outline`
- `0x0b/0x0e` 仍是内部 step/part type 值，需谨慎命名

这进一步支持：

- 请求发送前，客户端内部确实在围绕 trajectory step 做一次中间态整理
- `planner_response` 不是抓包才有的“响应后概念”，而是发送链内部真实存在的 step kind

#### 4. `BuildGenerateContentRequest` 的确在消费一组 trajectory/step 相关中间状态

这轮反编译里能看到：

- 它不是单纯从 request body 拿几颗字符串就发请求
- 中间会维护一大块局部状态
- 多次读写 `+0x140/+0x148`、`+0x108/+0x120/+0x128` 这类槽位
- 并在循环里处理一组 step-like 输入，再交给 `StreamGenerateContent`

更重要的是：

- **本轮仍未拿到一条“`requestId.step = 某个局部槽位`”的直接静态闭环**

所以当前只能说：

- `BuildGenerateContentRequest` 确实在消费 trajectory/step 相关中间态
- 但它如何精确算出 `4 / 8 / 11 / 21 / 24 / 32 / 38`，本轮仍未被静态写死

#### 5. `StreamGenerateContent` 自身更多像最终 transport 层

这轮反编译表明：

- 它会继续消费 builder 传下来的 helper/中间对象
- 会组装多组请求发送/流式处理结构
- 但本轮没有新增证据表明“step 的真实来源在 `StreamGenerateContent` 内部才被决定”

因此当前更稳的边界仍是：

- `step` 的决定更像发生在上游 builder / trajectory 中间态层
- `StreamGenerateContent` 更像最后一层 transport/serialization

#### 6. `GetCascadeTrajectory` / `GetCascadeTrajectoryGeneratorMetadata` 的静态地位被再次确认

反编译直接显示：

- `Server.GetCascadeTrajectory`
- `Server.GetCascadeTrajectoryGeneratorMetadata`
- `Server.GetUserTrajectory`
- `Server.GetUserTrajectoryDescriptions`
- `Server.StreamUserTrajectoryReactiveUpdates`

这些不是 descriptor 幻影，而是这版 binary 的真实 server 方法。

### 本轮最重要的负结论

**这轮反编译仍然没有把下面这件事静态闭环：**

- `agent requestId.step == 那轮 planner_response.stepIndex`
- 以及我们当前代码里使用的步长近似：
  - 首轮 `4`
  - 首次普通继续 `+4`
  - 后续普通继续 `+3`
  - 工具轮次 `+2 + 新增 tool step 数`

也就是说：

- 这条规则目前仍然是 **capture-driven heuristic**
- 不是反编译直接证明的“真实实现”

### 因此当前最稳的结论更新为

- **结构层**：已被反编译强力证实
  - `trajectory_id / cascade_id` 双轨
  - `AddOrUpdateCascadeStep` 的 `CASCADE(1)` patch-up
  - `planner_response` 的内部存在
  - `GetCascadeTrajectory* / StreamUserTrajectoryReactiveUpdates` 的真实 server 面
- **步长层**：仍以 live capture 为准
  - 现代码里的推进规则只能称为“高拟合近似”
  - 不能写成“已经被反编译证实的真实 step 生成算法”

## 附录 B：2026-03-12 反编译 Round 391

这轮不再泛看整条发送链，而是专门补了 **step helper cluster** 的反编译，产物是：

- 脚本：`tools/AGRound391StepHelperChain.java`
- 输出：`/tmp/ghidra_round391_step_helper_chain.txt`

### 1. `requestId.step` 更像来自 trajectory parent/chat-start 语义，不像简单计数器

这轮最重要的新发现，是 `requestId.step` 的静态来源进一步收紧到了 **trajectory helper**，不是 interceptor：

- `utils.GetLastParentStepIndex` = `0x1010865c0`
- `FUN_101086420` = `0x101086420`（`GetLastParentStepIndex` 内部递归 helper）
- `utils.GetLastChatStartMetadata` = `0x1010867d0`
- `utils.FilterTrajectorySteps` = `0x101086ca0`
- `prompt.GetTrajectoryReference` = `0x1013eb6f0`
- `TrajectoryChatConverter.TrajectoryToChatMessagesToTokenLimitOrStepIndex(Safe)` = `0x1012d6240 / 0x1012d7c40`

这意味着更稳的静态边界已经不是：

- “发送前简单算一个第 N 次消息”

而是：

- **先围绕 trajectory / parent-step / chat-start metadata 建出局部视图**
- **再按 token limit 或 step index 把 trajectory 转成 prompt/messages**

### 2. `FUN_101086420` 明显不是普通 getter，而是“父 step 归并器”

`FUN_101086420` 的反编译显示：

- 它会递归消费单个 step 引用、step 切片或其它嵌套结构
- 会在循环里对 step 切片逐项递归调用自身
- 最终返回一颗 tagged object，而不是裸整数

`GetLastParentStepIndex` 则把这颗 helper 包在一层 range 遍历里：

- 遍历 `param_6 + step_index * 8` 指向的 step 列表
- 对每个 step 取 `+0x10` 内的内部对象
- 再次调用 `FUN_101086420(...)`

这更像是在做：

- **沿 parent-step 链回溯**
- **提取“最后一个可视作 parent 的 step 引用”**

而不是简单的 `current_step + 1` 或 `message_count + k`。

### 3. `GetLastChatStartMetadata` 提示 `start_step_index` 来自 chat-start 边界

`GetLastChatStartMetadata` 内部会继续走：

- `0x101086b40`
- `0x101086730`

然后再从返回结构里取值。

结合 proto getter：

- `(*ChatStartMetadata).GetStartStepIndex` = `0x1008b7110`
- `(*CortexPlanState).GetCurrentStepIndex` = `0x1008ae330`
- `(*CortexTrajectoryReference).GetStepIndex` = `0x1008b5300`

更稳的静态解释变成：

- `start_step_index` 并不是发送链临时造出来的数字
- 它更像 **最近一轮 chat-start / plan-state** 的边界元数据
- `current_step_index` 则是 plan/trajectory 当前状态上的另一颗 runtime 值

这和 binary 里已出现的字符串：

- `current_step_index`
- `start_step_index`
- `group_tools_with_planner_response`
- `require_full_planner_response`

是同向证据。

### 4. `TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe` 坐实了“按 step 截 trajectory 再转 prompt”

`TrajectoryChatConverter.TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe` 这组函数并不是普通 formatter：

- 它会反复扫描 step-like 结构
- 把满足条件的 step 追加进中间 slice
- 同时维护当前位置、容量和下一个待处理节点

更关键的是，函数名本身就已经把语义写死：

- **ToTokenLimitOrStepIndex**

这说明客户端内部确实存在一条：

- **trajectory -> 按 stepIndex 截断 -> chat messages/prompt**

的稳定转换链。

对 `requestId.step` 的意义是：

- 它更可能是在标记“本轮 prompt/trajectory 视图截止到哪一个内部 step”
- 而不是“这是第几次 HTTP 请求”

### 5. `processToolMessage` 仍然不像最终 step 公式

这轮重新看 `processToolMessage` 后，判断更明确：

- 它本体很小
- 更像 tool message 的 oneof / 包装转换
- 会走一组 protobuf/internal helper
- 但没有出现“根据 tool 数推导最终 requestId.step”的直接静态证据

所以当前更稳的定位是：

- `processToolMessage` 会影响 builder 里的 message/step 中间态
- **但它不是最终 step 公式本体**

### 6. 对 `BuildGenerateContentRequest` 的更新判断

Round 388 的大窗口和这轮 helper cluster 合起来后，边界比之前清楚：

- `BuildGenerateContentRequest` 仍然是 request 组装主入口
- 它会消费大量 trajectory/step 局部槽位
- 会调用：
  - `buildFunctionDeclarations`
  - `buildToolConfig`
  - `getSessionID`
  - `MigrateChatMessagePromptMedia`
- 但 `requestId.step` 的真实来源更像已经在它上游的 trajectory helper 里被准备好了

也就是说，更合理的分层是：

- **helper 层决定 step 语义**
- **builder 层消费 step 语义并序列化到请求**
- **stream 层只负责 transport**

### 7. 本轮新增后的最稳结论

现在可以比上一轮更严格地说：

- `requestIDInterceptor` 不是 `requestId.step` 的主来源；它更像通用 per-call request id/context plumbing
- `requestId.step` 的静态来源已经明显靠近：
  - parent-step 回溯
  - chat-start metadata
  - trajectory-to-chat conversion
- 当前代码里的 `4 / +4 / +3 / tool-delta` 仍然只是 **capture-driven heuristic**
- 但它不再只是“缺公式”，而是已经知道公式大概率属于：
  - **trajectory helper + plan/chat-start state**
  - 不是外层 HTTP builder 或 interceptor 的简单算术

## 附录 C：2026-03-12 反编译 Round 392

这轮继续只打 helper cluster，脚本和原始输出分别是：

- 脚本：`tools/AGRound392StepInnerHelpers.java`
- 输出：`/tmp/ghidra_round392_step_inner_helpers.txt`

目标只盯：

- `0x101086b40`
- `0x101086730`
- `0x1010869b0`

并顺手把两个相邻的 step/task helper 一起拉出来：

- `GetNumToolCallsBetweenIndices`
- `GetTaskTransition / GetCurrentTaskDetails`

### 1. `0x1010869b0` 更像“单个 step -> 可过滤中间结构”的包装器

`FUN_1010869b0` 的形状很清楚：

- 入口参数是单个对象指针
- 它立刻取 `param_1 + 0x10`
- 然后把这块结构丢给 `FUN_101086730(...)`
- 成功后再把原对象头部和 `FUN_101086730(...)` 的结果包成一颗新对象返回

而 `FilterTrajectorySteps` 正是逐个 step 调它：

- 遍历 trajectory step slice
- 对每个 step 执行 `FUN_1010869b0(step)`
- 无错误时把返回对象追加进结果 slice

更稳的解释就是：

- `FilterTrajectorySteps` 不是在直接算数字 step
- 它是在把原始 trajectory step **投影/裁剪成一类更适合后续消费的中间结构**

### 2. `0x101086730` 是递归树变换器，不是 step 自增器

`FUN_101086730` 的递归模式非常明显：

- 如果 `param_1 == 0`，直接返回空
- 否则先复制/分配一颗新节点
- 然后分别处理 3 条子边：
  - `*piVar10`
  - `piVar10[2]`
  - `piVar10[1]`
- 其中：
  - 左/右两条边继续递归调用 `FUN_101086730`
  - 中间那条边走 `FUN_101086b40`

也就是说，这里处理的是一种：

- **树/图节点 + 子树 + 子节点切片**

而不是：

- “当前 step index + 1”

所以从静态结构上已经可以排除一种错误理解：

- `requestId.step` 不是在这层被当作普通顺序号递增出来的

### 3. `0x101086b40` 是对节点切片的 map/filter 包装器

`FUN_101086b40` 又是另一种形状：

- 输入是 `int *param_1`，即一颗 slice/header 风格对象
- 内部按 `iVar5 + iVar2 * 8` 遍历元素
- 每个元素都调用 `FUN_1010869b0(...)`
- 无错误时把结果收集到新 slice

这说明：

- `0x101086730` 处理的是 **递归节点**
- `0x101086b40` 处理的是 **节点切片**
- `0x1010869b0` 是 **单个 step 的投影包装**

三者合起来更像一条：

- **trajectory step -> 递归投影 -> 过滤后的中间树**

而不是某种纯算术 step counter。

### 4. `GetLastChatStartMetadata` 的真实语义更清楚了

结合 Round 391 和这轮：

- `GetLastChatStartMetadata`
  - 先走 `FUN_101086b40(in_x3)`
  - 再在结果某个字段非空时走 `FUN_101086730(...)`

这基本说明它不是简单“取最后一个 metadata 字段”，而是在做：

- 先把一组候选 step/tree 做过滤/投影
- 再从其中一支递归提取 chat-start 相关结构

因此：

- `start_step_index` 更像来自 **chat-start 边界投影后的结构**
- 不是 HTTP builder 即席算出来的数字

### 5. `GetNumToolCallsBetweenIndices` 没有给出“tool 数决定 step”的静态证据

这轮顺手补看的 `GetNumToolCallsBetweenIndices` 很关键，因为它给出的是一个负证据：

- 当前反编译窗口里，它只把 `param_4` 写进返回结构
- 没有出现任何 trajectory 扫描、step 遍历或 tool-call 计数逻辑

所以目前**没有**静态证据支持：

- `requestId.step` 由 “工具调用数量” 直接算出

这会进一步压低当前代码里 `tool-delta` 那部分 heuristic 的可信度：

- 它仍然可以作为抓包拟合近似
- 但不能写成“静态已证实”

### 6. `GetTaskTransition / GetCurrentTaskDetails` 更像 task 层观察器，不像 requestId.step builder

这两颗函数当前更像：

- 从 step/filter 结果里取 task transition
- 生成 current task details 的观察对象

它们的静态位置更偏：

- task 状态解释
- UI/状态层消费

而不是：

- 直接参与 `requestId.step` 的第四段数值构造

### 7. Round 392 后的更严格结论

现在可以把 `requestId.step` 的来源进一步收紧成：

- **trajectory step 的递归投影/过滤结果**
- **chat-start / parent-step 边界语义**
- **随后被 builder 用作 trajectory reference / prompt 截断边界**

而下面这些东西，当前仍然**没有**被静态坐实为公式主体：

- `requestIDInterceptor`
- `processToolMessage`
- `GetNumToolCallsBetweenIndices`
- 纯粹的 “消息数 + 常量偏移”

因此当前最稳的表述更新为：

- `requestId.step` 很可能是 **某个投影后 step-tree 里的有效边界 step**
- 它与 `planner_response.stepIndex` 在 live capture 上高度对齐
- 但静态上还没闭环到“第四段最终就在某一行被格式化成 planner_response.stepIndex”

## 附录 D：2026-03-12 反编译 Round 393-394

这两轮开始按“第二条路”走：不再继续扩 helper 树，而是直接看

- `getStreamingTextCompletion`
- `BuildGenerateContentRequest`

之间的 **state packing / sink** 关系。

产物：

- `tools/AGRound393BuildReqStepSink.java`
- `tools/AGRound394InspectBuilderTypes.java`
- `/tmp/ghidra_round393_buildreq_step_sink.txt`
- `/tmp/ghidra_round394_builder_types.txt`

### 1. `BuildGenerateContentRequest` 更像 packed-state consumer，不像 step 语义的原始生产者

Round 388 的大窗口里，`getStreamingTextCompletion` 在调用 `BuildGenerateContentRequest` 之前，会先把一整块局部状态从：

- `+0x268 / +0x270 / +0x278 / +0x290 / +0x298 / +0x2a8`
- `+0x2c8 .. +0x318`

拷到另一块紧凑区域：

- `+0x140 .. +0x1bd`

然后才执行：

- `func_0x0001014cb280()` 即 `BuildGenerateContentRequest`

也就是说，builder 拿到的并不是“原始 trajectory/tree”，而是 caller 已经准备好的 **packed state**。

因此第二条路的新增结论其实很重要：

- **`BuildGenerateContentRequest` 主要负责消费/序列化这块 packed state**
- **step 语义本身更可能在 `getStreamingTextCompletion` 调 builder 之前就已经确定**

这比“继续在 builder 末端找一个裸 `stepIndex = ...`”更符合当前静态证据。

### 2. `getStreamingTextCompletion` 才是更接近 step sink 的位置

当前能看到它在调用 builder 前做了这些事：

- 先处理输入 message 切片
- 组装一批中间对象和 flags
- 把上游结构化状态搬运到 `+0x140..+0x1bd`
- 再调用 `BuildGenerateContentRequest`

所以更稳的分层更新为：

- `trajectory helper` 负责 **投影/过滤 step-tree**
- `getStreamingTextCompletion` 负责 **把 step-tree 相关语义打包成 builder state**
- `BuildGenerateContentRequest` 负责 **把 packed state 序列化成最终请求对象**

这比上一轮的“helper -> builder -> stream”又细了一层。

### 3. `BuildGenerateContentRequest` 内部暂未暴露“直接写 stepIndex”的显式语句

这轮继续看 builder 本体后，新增的是一个重要的负结论：

- 现在虽然能看到它会消费 `+0x140/+0x148/+0x168/+0x178/+0x198...` 这批 packed slots
- 也能看到它会继续调用：
  - `buildFunctionDeclarations`
  - `buildToolConfig`
  - `getSessionID`
  - `StreamGenerateContent`
- 但仍然**没有**在当前窗口里出现一条可以直接写成：
  - `trajectory_reference.step_index = ...`

的静态闭环语句。

这反而进一步支持：

- 真正决定“第四段 step 值”的，更可能是 builder 之前那层 packed-state 准备逻辑

### 4. `encoding/json.Marshal` 是旁路，不是 step sink

Round 394 把一个之前不明的调用钉出来了：

- `0x10013e560 = encoding/json.Marshal`

它出现在 builder 返回之后的后续逻辑里，但从语义上看更像：

- 日志/调试/转储

而不是：

- 构造 `trajectory reference.step_index`

所以这条可以排除，不用再围绕它扩。

### 5. 当前第二条路的最稳结论

到 Round 394 为止，第二条路已经能得出一个比之前更有用的判断：

- **如果继续找 `requestId.step` 的最终静态来源，最值得追的不是 builder 尾部**
- **而是 `getStreamingTextCompletion` 里调用 `BuildGenerateContentRequest` 前那段 `+0x2c8..+0x318 -> +0x140..+0x1bd` 的 state packing**

换句话说：

- helper 层给出 step-tree
- caller 层把 step-tree 压成 packed state
- builder 层再把 packed state 变成请求

现在剩下真正最值钱的点，就是把这段 packing 里的每个关键槽位继续对名，找出：

- 哪一槽代表 trajectory reference
- 哪一槽代表 chat-start / current-step 边界
- 哪一槽最后对应到 requestId 第四段

### 6. 继续追 packing 源槽位后的新增判断

这轮继续把 `getStreamingTextCompletion-range1` 里 `+0x2a8..+0x318` 的来源往前看了一层，新增结论是：

- `+0x2f8 / +0x300 / +0x308 / +0x310 / +0x318`
  - 现在越来越像 **HTTP/send 链**
  - 已能直接对上：
    - `constructCodeAssistEndpointWithParams`
    - `setHeaders`
    - `sendStreamRequest`
    - `getCAICProject`
  - 所以这组槽位大概率**不是** `requestId.step` 的核心来源

- 真正还像 step 语义候选的，反而是：
  - `+0x268 / +0x26c`
  - `+0x270 / +0x278 / +0x290`
  - `+0x298 / +0x2a8`
  - 以及它们被复制到：
    - `+0x198 / +0x1a0 / +0x1a8 / +0x1b0 / +0x1b4 / +0x1b8 / +0x1bc / +0x1bd`

因此第二条路现在已经可以再细化一层：

- `+0x2f8..+0x318` 更像 **send/runtime side**
- `+0x268..+0x2a8` 更像 **builder payload / step-boundary side**

这能显著减少下一轮的搜索面，不需要再把 send 链和 step 链混在一起看。

## 附录 E：2026-03-12 反编译 Round 395-396

这轮继续深挖 `getStreamingTextCompletion-range1`，但重点不是再看 helper，而是纠正一个层级边界：

- 脚本：`tools/AGRound395Range1SlotWindows.java`
- 脚本：`tools/AGRound396DisasmRange1Full.java`
- 输出：`/tmp/ghidra_round396_disasm_range1_full.txt`

### 1. 需要先纠正一个误区：`+0x268..+0x2a8` 不是 caller 的源槽位

这轮最重要的新认识其实是一个**纠偏**：

- 之前把 `+0x268..+0x2a8` 当成了 `getStreamingTextCompletion-range1` 的“源槽位候选”
- 但重新对照 Round 388 的 caller/builder 两层后，更准确的边界应是：

#### caller (`getStreamingTextCompletion`) 跨函数传递的 packed region

- `+0x140 .. +0x1bd`

#### builder (`BuildGenerateContentRequest`) 自己的本地 packed region

- `+0x268 .. +0x2a8`

也就是说：

- **caller 真正传给 builder 的，是 `+0x140..+0x1bd`**
- **builder 再把这批参数重新落到自己本地的 `+0x268..+0x2a8` 等槽位**

所以后续如果继续找 `requestId.step`，必须以：

- `caller 0x140..0x1bd`

为主入口，而不能把 `builder 0x268..0x2a8` 误当成跨函数原始来源。

### 2. `BuildGenerateContentRequest` 入口参数和 caller packed-state 的映射关系已经能粗对齐

结合 Round 388 的 builder 入口复制段，现在可以做一版粗映射：

#### caller side

- `0x140 <- 0x2c8`
- `0x148 <- 0x2d0`
- `0x150 <- 0x2d8`
- `0x158 <- 0x2e8`
- `0x160 <- 0x2f0`
- `0x168 <- 0x2f8`
- `0x170 <- 0x300`
- `0x178 <- 0x308`
- `0x180 <- 0x310`
- `0x188 <- 0x318`
- `0x190 <- 0x320`
- `0x198 <- 0x270`
- `0x1a0 <- 0x278`
- `0x1a8 <- 0x290`
- `0x1b0 <- dword(0x268)`
- `0x1b4 <- dword(*(0x2a0) + 0x18)` 的派生值
- `0x1b8 <- dword(0x26c)`
- `0x1bc <- byte(0x298)`
- `0x1bd <- byte(0x2a8)`

#### builder side

`BuildGenerateContentRequest` 入口会按顺序吃掉这批 packed 参数，再复制到自己的局部结构里：

- `param_1[0x00] -> caller 0x140`
- `param_1[0x08] -> caller 0x148`
- `param_1[0x10] -> caller 0x150`
- `param_1[0x18] -> caller 0x158`
- `param_1[0x20] -> caller 0x160`
- `param_1[0x28] -> caller 0x168`
- `param_1[0x30] -> caller 0x170`
- `param_1[0x38] -> caller 0x178`
- `param_1[0x40] -> caller 0x180`
- `param_1[0x48] -> caller 0x188`
- `param_1[0x50] -> caller 0x190`
- `param_1[0x58] -> caller 0x198`
- `param_1[0x60] -> caller 0x1a0`
- `param_1[0x68] -> caller 0x1a8`
- `param_1[0x70] -> caller 0x1b0`（至少会被当 `sdword` 读取）

这已经足够说明：

- `requestId.step` 真正相关的候选槽位，应该优先从 **caller 0x198 / 0x1a0 / 0x1a8 / 0x1b0 / 0x1b8** 这一尾段去看
- 而不是继续盯 `+0x2f8..+0x318`

### 3. `+0x1b0` 很可能是 requestType/模式字段，而不是 step

这轮最有信息量的一段，是 builder 开头这几行：

- 它会把 `dword(param_1 + 0x70)` 单独取出来
- 然后立刻喂给一颗 lookup helper
- 后续马上就会出现对 `"agent"` 的分支判断

因此 `caller 0x1b0` 现在更像：

- requestType enum / mode discriminator

而不像：

- `requestId.step`

这反过来又缩小了 step 候选范围：

- **`0x1b0` 更像“类型”**
- **`0x198 / 0x1a0 / 0x1a8 / 0x1b8` 更像“边界/索引/附加元数据”**

### 4. `+0x2f8..+0x318` 再次被确认是 send/runtime side

这轮继续看 caller 里的后续调用，边界更稳定了：

- `0x1014cfb30 = constructCodeAssistEndpointWithParams`
- `0x1014cfcf0 = setHeaders`
- `0x1014da6b0 = sendStreamRequest`
- `0x1014d6ab0 = getCAICProject`

这些调用直接吃的是：

- `+0x2f8`
- `+0x300`
- `+0x308`
- `+0x310`
- `+0x318`

所以这组槽位现在可以更明确地降级成：

- endpoint / header / transport / project

而不是：

- trajectory reference / step 边界

### 5. Round 396 后的最稳结论

现在第二条路已经能再精确一步：

- **跨函数真正值得继续打的是 caller `+0x198 / +0x1a0 / +0x1a8 / +0x1b8`**
- `+0x1b0` 更像 requestType discriminator
- `+0x2f8..+0x318` 已基本排除为 send/runtime side

也就是说，下一轮最合理的目标不再是“继续看 builder 尾部”，而是：

- **把 caller 尾段 `+0x198..+0x1bd` 里的每个槽位继续对名**
- 特别是：
  - `0x198`
  - `0x1a0`
  - `0x1a8`
  - `0x1b8`

它们现在是 `requestId.step` 最有希望的静态候选来源。

## 附录 F：2026-03-12 反编译 Round 397

这轮继续追 `caller 0x198 / 0x1a0 / 0x1a8 / 0x1b8`，但不是再盯裸偏移，而是利用一个交叉证据：

- 脚本：`tools/AGRound397ActiveTrajectoryDescriptor.java`
- 输出：`/tmp/ghidra_round397_active_trajectory_descriptor.txt`

### 1. 尾槽位看起来不像“单个 step 数字”，而像一颗六元描述符

在 `StreamUserTrajectoryReactiveUpdates` 的窗口里，能直接看到这段模式：

- `puVar22[0] -> 0x198`
- `puVar22[1] -> 0x1a0`
- `puVar22[2] -> 0x1a8`
- `puVar22[3] -> 0x1b0`
- `puVar22[4] -> 0x1b8`
- `puVar22[5] -> 0x1c0`

随后又立即复制为：

- `0xc0 .. 0xe8`

也就是说，这 4 个尾槽位并不是独立散落字段，而是来自一颗统一对象：

- **`puVar22` 六元组描述符**

### 2. 这颗六元组来自 `GetActiveTrajectoriesByWorkspace`

同一窗口前面已经能直接看到：

- `GetUserTrajectoryKeyToIdMap(...)`
- `GetActiveTrajectoriesByWorkspace(...)`
- `runtime.mapIterStart(...)`

然后才进入上面那段 `puVar22[0..5] -> 0x198..0x1c0` 的拷贝逻辑。

因此更稳的静态解释变成：

- `0x198 / 0x1a0 / 0x1a8 / 0x1b0 / 0x1b8 / 0x1c0`
  不是临时 request-only 字段
- 它们更像一颗 **active trajectory descriptor** 的 6 段投影

### 3. 这会再次压缩 `requestId.step` 的真实候选范围

这个交叉证据很重要，因为它说明：

- `0x198 / 0x1a0 / 0x1a8 / 0x1b8`
  并不天然等于“step / startStep / currentStep”
- 它们更可能是某颗 descriptor 的不同字段

换句话说，下一轮不该继续问：

- “哪一个偏移直接就是 `requestId.step`？”

而应该改成：

- **`puVar22[0..5]` 这颗 descriptor 各字段分别是什么？**
- **其中哪一段被 builder/request path 进一步拿去形成 `trajectory reference.step_index`？**

### 4. `+0x1b0` 依然更像 discriminator，不像最终 step

结合前几轮的 builder 入口判断：

- `0x1b0` 在 request 构造入口里更像模式/类型分流位
- 而现在它又只是这颗六元 descriptor 的第 4 段

因此当前更稳的判断仍然是：

- `0x1b0` 不像最终 `requestId.step`

### 5. Round 397 后的打法更新

到这里为止，第二条路已经从“盯尾槽位偏移”自然演化成：

- **先给 active trajectory descriptor 对字段语义**
- 再看 request path 里到底消费了 descriptor 的哪一段

> 更正：这轮拿到的 `puVar22[0..5] -> 0x198..0x1c0` 六元组，后续已确认属于 **`Server.GetUserTrajectoryDescriptions` 这条 server-side 路径**，不能直接回用到 `getStreamingTextCompletion -> BuildGenerateContentRequest` 的 request sink 分析。它对“descriptor 长什么样”有参考价值，但**不是** requestId 第四段的直接来源。

## 附录 G：2026-03-12 反编译 Round 398

这轮重新回到真正的 request 链，直接用原生 `objdump` 追：

- `GetChatMessage.func3` (`0x1014c7480`)
- `getStreamingTextCompletion` (`0x1014c8290`)

核心产物是 caller 到 callee 的**栈传参映射**。

### 1. 一个关键结构性发现：`0x268..0x2a8` 是 caller 传进来的栈参数

此前一直把 `getStreamingTextCompletion` 里的：

- `sp+0x268`
- `sp+0x26c`
- `sp+0x270`
- `sp+0x278`
- `sp+0x290`
- `sp+0x298`
- `sp+0x2a0`
- `sp+0x2a8`

当成“本函数内部源槽位”来追。

但这一轮看 ARM64 调用约定后，结论已经可以写死：

- `getStreamingTextCompletion` 入口先 `sub sp, sp, #0x250`
- 因此它读取的 `sp+0x258` 以后这批位置，实际上正好落在 **caller 的栈传参区**

也就是说：

- `0x268..0x2a8` 不是 callee 本地计算出来的
- 它们是 **`GetChatMessage.func3` 压栈传给 `getStreamingTextCompletion` 的额外参数**

### 2. `GetChatMessage.func3 -> getStreamingTextCompletion` 的真实尾参数映射

`GetChatMessage.func3` 当前静态上会从一颗配置/上下文对象 `iVar5 = *(in_x26 + 0x38)` 取出多颗字段，再把其中一部分放进栈上传给 `getStreamingTextCompletion`。

对 request sink 真正有价值的映射是：

#### caller 压栈

- `sp+0x18` 低 32 位 = `dword(iVar5 + 0x48)`
- `sp+0x18` 高 32 位 = `dword(iVar5 + 0xb0)`
- `sp+0x20` = `0`
- `sp+0x28` = `0`
- `sp+0x30` = `qword(iVar5 + 0xa0)`
- `sp+0x38` = `qword(iVar5 + 0xa8)`
- `sp+0x40` = `qword(in_x26 + 0x58)`
- `sp+0x48` = `0`
- `sp+0x50` = `qword(iVar5 + 0x98)`
- `sp+0x58` = `byte(iVar5 + 0xb8)`

#### callee 视角（`getStreamingTextCompletion`）

- `0x268` = `dword(iVar5 + 0x48)`
- `0x26c` = `dword(iVar5 + 0xb0)`
- `0x270` = `0`
- `0x278` = `0`
- `0x280` = `qword(iVar5 + 0xa0)`
- `0x288` = `qword(iVar5 + 0xa8)`
- `0x290` = `qword(in_x26 + 0x58)`
- `0x298` = `0`
- `0x2a0` = `qword(iVar5 + 0x98)`
- `0x2a8` = `byte(iVar5 + 0xb8)`

### 3. 这会立即压缩 requestId.step 的候选范围

结合此前的 packed-state 复制：

- `0x198 <- 0x270`
- `0x1a0 <- 0x278`
- `0x1a8 <- 0x290`
- `0x1b0 <- dword(0x268)`
- `0x1b4 <- dword(*(0x2a0) + 0x18)`
- `0x1b8 <- dword(0x26c)`
- `0x1bc <- byte(0x298)`
- `0x1bd <- byte(0x2a8)`

现在可以直接做两条硬排除：

- `0x198 = 0`
- `0x1a0 = 0`
- `0x1bc = 0`

所以它们**不可能**是 requestId 第四段。

这意味着第四段真正还值得追的，只剩：

- `0x1a8 = qword(in_x26 + 0x58)`
- `0x1b0 = dword(iVar5 + 0x48)`
- `0x1b4 = dword(*(iVar5 + 0x98) + 0x18)`
- `0x1b8 = dword(iVar5 + 0xb0)`
- `0x1bd = byte(iVar5 + 0xb8)`

### 4. `0x1b0 / 0x1b8 / 0x1bd` 现在明显属于 caller config/context 对象尾字段

这轮最有价值的一点是：

- `0x1b0` 不再是“神秘本地槽位”
- 它现在已经明确可回溯到 `iVar5 + 0x48`

同样：

- `0x1b8 -> iVar5 + 0xb0`
- `0x1bd -> iVar5 + 0xb8`
- `0x1b4 -> *(iVar5 + 0x98) + 0x18`

也就是说，`requestId.step` 的最后候选来源，现在已经从“callee 栈偏移”进一步缩成了：

- **caller config/context 对象 `iVar5` 的尾字段族**
- 外加一颗从 `iVar5+0x98` 指过去的子对象字段

### 5. Round 398 后的最稳结论

到这里为止，request path 的边界已经比之前清楚很多：

- `0x198 / 0x1a0 / 0x1bc` 已可排除
- `0x1a8 / 0x1b0 / 0x1b4 / 0x1b8 / 0x1bd` 仍是 requestId 第四段候选
- 但它们已经不再是“无名槽位”，而是 caller 侧对象字段：
  - `in_x26 + 0x58`
  - `iVar5 + 0x48`
  - `*(iVar5 + 0x98) + 0x18`
  - `iVar5 + 0xb0`
  - `iVar5 + 0xb8`

因此下一轮真正值得打的目标已经变成：

- **给 `iVar5` 这颗对象本体对结构**
- 特别是它的尾字段：
  - `+0x48`
  - `+0x98`
  - `+0xb0`
  - `+0xb8`

只要把这几个字段落到真实业务语义，`requestId.step` 的来源基本就能闭环了。

## 附录 H：2026-03-12 反编译 Round 399

这轮把 caller 侧对象 `iVar5/x23` 继续往上钉了一步，结果已经足够把 request 链里几个关键字段实名化。

### 1. `x23/iVar5` 基本已经可以实名为 `api_server_pb.GetChatMessageRequest`

新的静态交叉证据来自两边：

- `GetChatMessage.func3` 里对 `x23/iVar5` 的取字段形态
- 文档中已确认的 `api_server_pb.GetChatMessageRequest` getter 偏移

现在两者已经能直接对上：

- `iVar5 + 0x48` = `requestType`
- `iVar5 + 0x50` = `configuration`
- `iVar5 + 0x58` = `experimentConfig`
- `iVar5 + 0x60..0x70` = `tools`
- `iVar5 + 0x78` = `toolChoice`
- `iVar5 + 0x80` = `systemPromptCacheOptions`
- `iVar5 + 0x88..0x90` = `chatModelName`
- `iVar5 + 0x98` = `trajectoryReference`
- `iVar5 + 0xa0..0xa8` = `promptId`
- `iVar5 + 0xb0` = `providerSource`
- `iVar5 + 0xb4` = `language`
- `iVar5 + 0xb8` = `enableAiCredits`

这意味着前一轮留下的 4 个候选尾槽位，当前已经可以进一步实名成：

- `0x1b0 <- GetChatMessageRequest.requestType`
- `0x1b8 <- GetChatMessageRequest.providerSource`
- `0x1bd <- GetChatMessageRequest.enableAiCredits`
- `0x1b4 <- dword(GetChatMessageRequest.trajectoryReference + 0x18)`  
  这一颗**不是** step，而是 `CortexTrajectoryReference` 的另一段字段（见下）

### 2. `trajectoryReference(+0x98)` 是单独透传的，不和尾槽位混在一起

这轮最关键的新硬结论是：

- `GetChatMessage.func3 -> getStreamingTextCompletion` 的调用链里
- `GetChatMessageRequest.trajectoryReference(+0x98)` 会以**独立栈参数**的形式透传
- 它不是通过 `0x1a8 / 0x1b0 / 0x1b8` 这些尾槽位间接混进去的

在 `getStreamingTextCompletion` 的汇编里可以直接看到：

- `sp+0x2a0` 持有这颗指针
- `BuildGenerateContentRequest` 前会先读取 `sp+0x2a0`
- 后续 `StreamGenerateContent` 调用点也直接把 `sp+0x2a0` 作为一颗独立参数继续往下传

因此 requestId 第四段的真正来源，应继续优先挂在：

- **`GetChatMessageRequest.trajectoryReference`**

而不是：

- `providerSource`
- `enableAiCredits`
- `requestType`

这些尾字段。

### 3. `0x1b4` 也不是 step，它来自 `trajectoryReference + 0x18`

前一轮里还保留了 `0x1b4` 这个候选。

现在已经可以更精确地纠正它：

- 在 `getStreamingTextCompletion` 打包 builder state 时：
  - `sp+0x2a0 = GetChatMessageRequest.trajectoryReference`
  - `ldrsw x2, [x1, #0x18]`
  - 再把这颗 `x2` 写进 builder packed-state 的 `0x1b4`

而根据已确认的 `CortexTrajectoryReference` getter 布局：

- `+0x18 = trajectory_type`
- `+0x1c = step_index`

所以：

- **`0x1b4 = trajectory_type`**
- **不是 `step_index`**

这又进一步缩小了 requestId.step 的真正静态来源：

- 它不在 `0x1b4`
- 仍然应优先从 **直接透传的 `trajectoryReference` 指针** 上去找

### 4. 这轮之后，requestId.step 的主嫌疑已经收敛成一条很窄的链

现在更合理、也更精确的链路已经变成：

- `GetChatMessageRequest.trajectoryReference(+0x98)`
- `GetChatMessage.func3` 原样携带
- `getStreamingTextCompletion` 继续以独立参数透传
- `StreamGenerateContent` 再从这颗 `trajectoryReference` 上读：
  - `+0x08/+0x10 = trajectory_id`
  - `+0x1c = step_index`

也就是说，到这一步为止，`requestId.step` 的静态来源已经不再是一个开放问题：

- **它主链上仍然就是 `trajectoryReference.step_index`**

剩下没闭环的，不再是“step 从哪来”，而是：

- **`GetChatMessageRequest.trajectoryReference` 这颗对象本身是谁构造出来的**
- **以及它的 `step_index` 在更上游为何正好等于 live 里的 `planner_response.stepIndex`**

### 5. Round 399 后最合理的下一刀

如果继续往下打，最值钱的目标已经不是：

- `requestType`
- `providerSource`
- `enableAiCredits`
- `promptId`

而是：

- **谁构造了 `GetChatMessageRequest.trajectoryReference`**
- **它的 `+0x1c(step_index)` 在 request 发出前是在哪条上游链上被填入的**

也就是下一轮应该转去：

- `GetChatMessage` 外层里 `GetChatMessageRequest(+0x98)` 的生产点
- 以及和 `trajectoryReference` 直接相关的 builder/helper

## 附录 I：2026-03-12 反编译 Round 400

这轮继续只打 `GetChatMessageRequest.trajectoryReference(+0x98)` 的生产点，不再扩散到别的 request 字段。

### 1. 当前版本里，`modelRequestToGetChatMessageRequest` 已经给出一条直接写入链

虽然 Ghidra 对当前 `0x101a432d0` 的 decompile 不够友好，但原生 `objdump` 已经足够说明问题：

`modelapiccpa.(*Client).modelRequestToGetChatMessageRequest` 当前窗口里可以直接看到：

- `ldr x1, [sp, #0x60]` 取源对象
- `ldr x1, [x1, #0x70]`
- `str x1, [x0, #0x98]`

其中 `x0` 是新建的 `api_server_pb.GetChatMessageRequest`。

也就是说，当前 binary 里已经存在一条**明确的当前版本写入链**：

- **源对象 `+0x70` -> `GetChatMessageRequest.trajectoryReference(+0x98)`**

这条证据比此前“从 getter 偏移和 caller 透传反推”更硬，因为它是**直接 store 指令**。

### 2. 同一窗口里还能把几个相邻字段一起钉实

同一个 current window 里还能同时看到：

- `source + 0x78 -> request + 0x48`  
  也就是 `requestType`
- `source + 0x68 -> request + 0x50`  
  也就是 `configuration`
- `source + 0x58 -> request + 0x3c`  
  也就是 `internalChatModel`
- `source + 0x60 -> request + 0x40`  
  也就是 `customModelInfoOverride`
- `source + 0x70 -> request + 0x98`  
  也就是 `trajectoryReference`

因此当前已经可以把 `modelRequestToGetChatMessageRequest` 的作用收紧为：

- **把一颗更上游的“model request”对象映射成 `api_server_pb.GetChatMessageRequest`**

并且 `trajectoryReference` 不是在这里新建的，而是**从源对象原样搬运过来**。

### 3. 这条 builder 当前没有直接生成 `trajectoryReference.step_index`

这条窗口的价值也在于它同时给出了一条负结论：

- `modelRequestToGetChatMessageRequest` 只做了 **source + 0x70 -> request + 0x98** 的指针级复制
- 没有在这里显式去写：
  - `trajectoryReference + 0x1c`
  - 或任何 step-index 计算逻辑

所以这轮之后，`requestId.step` 的问题又收紧了一层：

- `GetChatMessageRequest.trajectoryReference` 的**直接生产点**，当前已落到 `modelRequestToGetChatMessageRequest`
- 但它的 `step_index(+0x1c)` **仍然来自更上游的 source object**

### 4. 因此剩下的真正问题已经非常明确

到这一步为止，链路已经可以写成：

- 上游 source request/object
  - 持有 `trajectoryReference` at `+0x70`
- `modelRequestToGetChatMessageRequest`
  - `source + 0x70 -> GetChatMessageRequest + 0x98`
- `GetChatMessage.func3`
  - 原样透传 `GetChatMessageRequest.trajectoryReference(+0x98)`
- `getStreamingTextCompletion`
  - 继续透传
- `StreamGenerateContent`
  - 直接读取 `trajectoryReference.step_index(+0x1c)`

所以现在真正还没闭环的已经只剩：

- **source object 到底是什么类型**
- **source object + 0x70 里的 `trajectoryReference` 是谁构造出来的**
- **那颗 `trajectoryReference.step_index(+0x1c)` 在更上游哪条链上被填进去**

### 5. Round 400 后的下一刀

如果继续，最值得打的就不再是 `GetChatMessageRequest` 这一层了，而是：

- **`modelRequestToGetChatMessageRequest` 的 source object 类型**
- **谁给 source `+0x70` 填了 `CortexTrajectoryReference`**

## 附录 J：2026-03-12 反编译 Round 401

这轮继续追 `modelapiccpa`，但拿到的最有价值结果反而是一条**负结论**。

### 1. `modelapiccpa.Generate` 当前没有外部 direct caller

用当前 binary 做了直接 callsite 搜索后，命中只有：

- `modelapiccpa.Generate -> modelRequestToGetChatMessageRequest`
- `modelapiccpa.Generate -> modelapiccpa.GetChatMessage`

**没有**发现其它函数 direct `bl 0x101a43190` 调 `modelapiccpa.Generate`。

这意味着：

- `modelapiccpa` 当前至少在这版 binary 里，不像标准 chat 主链上的高频入口
- 它更像一条**局部 adapter / 特定路径**，而不是我们应该继续默认优先深挖的“主生产链”

### 2. 因而 `modelapiccpa` 里那条 `+0x70 -> +0x98` 只能算旁证

上一轮拿到的硬证据仍然成立：

- `modelRequestToGetChatMessageRequest` 会把 `source + 0x70` 直接写进 `GetChatMessageRequest(+0x98)`

但加上这轮的 caller 负证据后，当前更稳的表述应该改成：

- 这条写入链**证明了** `trajectoryReference(+0x98)` 可以被显式生产
- 但它当前更像 **旁路/局部 adapter 证据**
- 不能继续当成标准 chat 主链的唯一或首选生产链

### 3. 当前更值得继续打的还是标准 `CodeAssistClient.GetChatMessage` 主链

所以到 Round 401 为止，主次应改成：

#### 主链

- `CodeAssistClient.GetChatMessage`
- `GetChatMessage.func3`
- `getStreamingTextCompletion`
- `StreamGenerateContent`

#### 旁证链

- `modelapiccpa.Generate`
- `modelRequestToGetChatMessageRequest`
- `modelapiccpa.GetChatMessage`

也就是说，后续如果继续追 `trajectoryReference.step_index` 的真实生产点，  
更合理的下一刀应该回到：

- **标准 `CodeAssistClient.GetChatMessage` 上游谁给 request `+0x98` 填值**

而不是继续在 `modelapiccpa` 这条局部 adapter 链上消耗太多轮次。

也就是说，下一轮应当从：

- `modelapiccpa.(*Client).Generate`
- 与 `modelRequestToGetChatMessageRequest` 相邻的 source-model/request builder

继续往上追。
所以如果继续最有效的下一刀，应当直接围绕：

- `puVar22[0]`
- `puVar22[1]`
- `puVar22[2]`
- `puVar22[4]`

这四段的真实语义下手，而不是继续把 `0x198/0x1a0/0x1a8/0x1b8` 当孤立偏移看。

## 附录 K：2026-03-12 反编译 Round 402

这轮重新回到**标准 chat 主链**，不再默认沿 `modelapiccpa` 深挖。

### 1. `CodeAssistClient.GetChatMessage` 的 direct caller 当前只剩 2 个

直接搜 current binary 的 `bl 0x1014c6d10`，当前只命中：

- `0x1014c48a4`：`CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`
- `0x101a43a64`：`modelapiccpa.(*Client).GetChatMessage`

这点很关键，因为它说明：

- 标准 chat 进入 `CodeAssistClient.GetChatMessage` 的 direct 入口并不多
- 后续继续往上追时，不需要再对全仓任意扩散

### 2. `ApiServerClient.GetChatMessage` 只是分流层，不是 request 生产点

当前 `ApiServerClient.GetChatMessage` (`0x1019299c0`) 的汇编窗口已经能直接看出：

- 先调用 `ShouldUseChatMessageLocal`
- 若走 local：
  - 进入 `api_server_client.GetChatMessageLocal`
- 若不走 local：
  - 取 `client + 0xc0` 的函数指针并 `blr`

因此这层当前更稳的定位是：

- **local vs remote dispatch**

而不是：

- 真正构造 `GetChatMessageRequest(+0x98)` 的生产点

### 3. `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1` 现在变成最值得打的上游 caller

再往上看 `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1`：

- 当前能直接看到它 `bl 0x1019299c0`
- 也就是显式调用 `ApiServerClient.GetChatMessage`

因此在标准 chat 主链里，它目前是一个更值得继续往上追的调用面。

比起 `modelapiccpa`，这条链更像“标准聊天封装层”而不是局部 adapter。

### 4. `modelapiccpa` 继续降级成旁证链

结合上一轮和本轮，当前更稳的主次应改成：

#### 主链

- `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1`
- `ApiServerClient.GetChatMessage`
- `CodeAssistClient.GetChatMessage`
- `GetChatMessage.func3`
- `getStreamingTextCompletion`
- `StreamGenerateContent`

#### 旁证链

- `modelapiccpa.Generate`
- `modelRequestToGetChatMessageRequest`
- `modelapiccpa.GetChatMessage`

### 5. Round 402 后最合理的下一刀

如果继续，最值得打的已经不再是 `modelapiccpa`，而是：

- **`ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1`**

要回答的关键问题只剩一个：

- 它传给 `ApiServerClient.GetChatMessage` 的 request
  - 是上游原样透传
  - 还是在本层预构造/改写

如果它在本层或其紧邻 helper 里就已经拿到一颗现成 `GetChatMessageRequest`，  
那 `trajectoryReference(+0x98)` 的标准 chat 上游生产点就很可能在这层附近闭环。

## 附录 L：2026-03-12 反编译 Round 403

这轮继续打标准 chat 主链，但新增结论依然偏**负证据**，并且很有价值。

### 1. `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1` 当前更像 request consumer / bridge

对当前版本 `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1` (`0x10192a660`) 的反编译与汇编一起看，当前能更稳地说：

- 它没有显式 `runtime_newobject(GetChatMessageRequest)`
- 它主要在做：
  - tool formatter / streaming wrapper 准备
  - channel / goroutine / bridge 对象装配
  - 最后 `bl 0x1019299c0 -> ApiServerClient.GetChatMessage`

因此这层现在更像：

- **拿一颗既有 request 去包装和转流**

而不像：

- 在这里现造 `GetChatMessageRequest`

### 2. outer 函数也更像 closure/capture 装配层

`ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy` (`0x10192a380`) 的当前窗口，同样主要在做：

- 汇总一批入参/局部值
- 组装 closure/capture 对象
- 起 goroutine / deferred bridge

当前也**没有**直接出现：

- `newobject(GetChatMessageRequest)`
- 然后再显式写 `+0x98`

所以这两层一起看，当前更稳的边界已经变成：

- `...Legacy`
- `...Legacy.func1`

都更像 **包装层**，不是 request 本体生产层。

### 3. 标准 chat 主链上的 request 生产点继续上移

结合前几轮已有结论：

- `CodeAssistClient.GetChatMessage` 会消费一颗已有 `GetChatMessageRequest`
- `GetChatMessage.func3` 会原样透传 `trajectoryReference(+0x98)`
- `getStreamingTextCompletion` / `StreamGenerateContent` 最终消费 `trajectoryReference.step_index(+0x1c)`

而这轮又确认：

- `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1`
  并不负责现造 request

因此当前最稳的表述是：

- **`trajectoryReference(+0x98)` 的真正生产点还在 legacy chat-streaming 入口之上**

### 4. Round 403 后最合理的下一刀

如果继续，最值得打的目标已经再次上移：

- **谁调用 `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy`**
- **它传进来的 request 是不是已经是一颗完整的 `GetChatMessageRequest`**

也就是说，下一轮不该再停在 legacy func1/outer，而应该直接查它的 caller/request 来源。

## 附录 M：2026-03-12 反编译 Round 404

这轮继续往上推了一层，但拿到的仍然主要是**层级边界的负证据**，而且已经足够指导后续不再浪费轮次。

### 1. `ApiServerClientV2.GetChatMessageAsStreamingChatCompletionLegacy` 也是接口转发层

当前 `ApiServerClientV2.GetChatMessageAsStreamingChatCompletionLegacy` (`0x101841590`) 的汇编窗口显示：

- 它先从 `client + 0x10` 取出一颗接口/实现对象
- 再从该接口表里取方法槽位并 `blr`
- 没有看到 `newobject(GetChatMessageRequest)`、`str ... [x?, #0x98]` 这类请求构造写入

因此它当前更像：

- **V2 facade / interface forwarder**

而不是：

- request 生产点

### 2. current binary 里也没找到 direct `bl 0x101841590`

对当前 binary 做 direct call 搜索后：

- 没有命中 `bl 0x101841590`

这进一步说明：

- `ApiServerClientV2.GetChatMessageAsStreamingChatCompletionLegacy`
  本身也不是一个“被很多上层直接调用的稳定静态 call target”
- 更像是通过接口方法值、wrapper 或更高层分发表间接进入

### 3. 到这一步，API wrapper 层已经基本都被排成“非生产层”

把前几轮合在一起，当前已经能比较稳地说：

#### 非 request 生产层

- `ApiServerClientV2.GetChatMessageAsStreamingChatCompletionLegacy`
- `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy`
- `...func1`
- `ApiServerClient.GetChatMessage`

它们共同特征是：

- 分流
- closure/capture 装配
- stream bridge
- 接口转发

但都没有出现“显式构造 `GetChatMessageRequest(+0x98)`”的强证据。

### 4. 因而后续最值得继续打的层级再次上移

到 Round 404 为止，更合理的收敛是：

- `trajectoryReference(+0x98)` 的生产点不在 API wrapper 层
- 也不在 legacy stream bridge 层
- 真正值得打的已经变成：
  - **更上游的 chat-panel / request builder**
  - **或者其它直接 `newobject(GetChatMessageRequest)` 的业务 builder**

也就是后续如果继续，应该优先回到：

- `IntentHandler.buildChatMessageRequest`
- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`
- 以及任何直接 `newobject(&DAT_108bd93c0)` 的当前版本业务构造点

而不是继续在 `ApiServerClientV2 / ApiServerClient legacy` 这些 wrapper 层消耗时间。

## 附录 N：2026-03-12 反编译 Round 405

这轮继续追 legacy chat-streaming 入口，但拿到了一条当前版本的**direct call 硬证据**。

### 1. 当前版本里，`CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` 的 direct caller 已确认

对 current binary 直接搜：

- `bl 0x1014c4380`

当前命中是：

- `0x101a43c18`

而该地址所属函数当前已能直接对齐为：

- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy` (`0x101a43bb0`)

也就是说，当前版本的 legacy chat-streaming 链条里，已经有一条明确的 direct call：

- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy`
  -> `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`

### 2. 这再次说明 `modelapiccpa` 更像 adapter，而不是标准 chat 主生产层

这条 direct call 很有价值，但它强化的不是“主链在这里”，而是：

- `modelapiccpa` 在当前版本里继续扮演 **adapter / wrapper**
- 它会把一整组参数原样搬给 `CodeAssistClient` 的 legacy 路径

因此前几轮的主次判断不变：

#### 更像 adapter/包装层

- `modelapiccpa.(*Client).GetChatMessage`
- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy`
- `ApiServerClientV2.GetChatMessageAsStreamingChatCompletionLegacy`
- `ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy`

#### 更值得继续追 request 生产点的层

- 直接 `newobject(GetChatMessageRequest)` 的业务 builder
- `IntentHandler.buildChatMessageRequest`
- 其它非 wrapper 的 request constructor

### 3. 当前最稳的结论更新

到 Round 405 为止，可以更稳地写成：

- `trajectoryReference(+0x98)` 在 `CodeAssistClient` 侧会被消费
- legacy streaming path 确实存在 `modelapiccpa -> CodeAssistClient` 的 direct adapter 调用
- 但这条链仍然没有证明 `modelapiccpa` 是标准 chat 的主 request 生产点

换句话说：

- 这条 current direct call 是**路径存在性的硬证据**
- 不是“上游 request 生产已经闭环”的证据

### 4. Round 405 后更合理的下一刀

如果继续，最值得打的仍然是：

- **当前版本里所有直接 `newobject(&DAT_108bd93c0 = GetChatMessageRequest)` 的业务 builder**

优先级建议：

1. `IntentHandler.buildChatMessageRequest`
2. `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`
3. 旧轮次已经命中的 `mquery.SubmitExternalCompletionRequest` / checkpoint builder（作为对照样本）

因为相比 wrapper / bridge 层，这些函数更有机会直接暴露：

- `trajectoryReference(+0x98)` 的写入
- 以及更上游 `step_index(+0x1c)` 的真实来源

## 附录 P：2026-03-12 反编译 Round 408

这轮把一个容易误判的点彻底纠正了：当前版本的

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` (`0x1014c4380`)

**不是最终 request builder，而是 goroutine / closure 外层。**

### 1. `0x1014c4380` 当前更像 closure capture + async launch

当前汇编窗口里，这个函数的形状很明确：

- 先把大量入参和尾参数 spill 到本地/调用者栈槽位
- `0x1014c44e4` 分配一颗新对象
- `0x1014c44f0` 开始把：
  - `func1` 入口地址
  - client / request 相关参数
  - 多颗 stack-passed 尾字段
  写进这颗对象
- 结尾调用：
  - `0x10005bb00`

而 `0x10005bb00` 的当前汇编形状不是普通 helper：

- 它把 `x1 = 0x10005bb60` 一类入口地址与 `x0` 组装进栈上结构
- 再调用 `0x10008e040`

这更像 Go runtime 的 **newproc / async launcher**，而不是普通业务函数。

因此，`0x1014c4380` 里看到的这些写入：

- `... [x0, #0x98]`
- `... [x0, #0xa8]`
- `... [x0, #0xb8]`

当前都更应该解释成：

- **closure capture struct 的字段**

而不是：

- `GetChatMessageRequest` 本体字段

### 2. 这意味着前一轮“outer 直接写 request+0x98”的读法需要降级

上一轮从当前汇编里看到：

- `0x1014c45dc: stp x1, x2, [x0, #0x98]`

当时它被视作“当前 legacy code path 在写 request `+0x98`”的候选证据。

这轮结合：

- `func1` 指针写入 `[x0]`
- 尾部 `0x10005bb00` 异步启动

已经足够说明：

- 这颗 `x0` 当前更像 **goroutine closure 环境对象**
- 不是最终 `GetChatMessageRequest`

所以这条证据现在应该修正为：

- `0x1014c4380` 捕获了一组会在后续 `func1` 中使用的尾参数
- 但 **不能** 再把 outer 的 `+0x98` 直接当成 request `trajectoryReference(+0x98)`

### 3. 当前真正的工作点在 `func1(0x1014c4660)`

进入：

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy.func1` (`0x1014c4660`)

之后，当前汇编会先从 `x26`（closure env）解包捕获字段：

- `x26 + 0x08 / 0x10`
- `x26 + 0x20 .. 0xc0`

再在本地栈上重组 packed state。

关键点在：

- `0x1014c48a4: bl 0x1014c6d10`

也就是当前 `func1` 会直接调用：

- `CodeAssistClient.GetChatMessage`

其调用前传入的是：

- `x0 = [sp + 0x230]`
- `x1 = [sp + 0x98]`
- `x2 = [sp + 0x210]`
- `x3 = [sp + 0x1d8]`

所以当前更稳的分层已经变成：

- `GetChatMessageAsStreamingChatCompletionLegacy` outer
  - 负责 **capture + async launch**
- `GetChatMessageAsStreamingChatCompletionLegacy.func1`
  - 负责 **解包 capture / 组装中间态 / 调用 `GetChatMessage`**

### 4. `modelapiccpa` 这一层当前也只是继续搬运尾参数

当前：

- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy` (`0x101a43bb0`)

在 callsite 前并没有本地生成新的 `trajectoryReference`。

它做的是：

- 从自己 caller 的 spill area 里取：
  - `sp + 0xd8 .. 0x110`
- 重新排到自己的：
  - `sp + 0x08 .. 0x40`
- 然后直接：
  - `bl 0x1014c4380`

这说明前面一直追的那颗值：

- outer 里看到的 `sp + 0x70`

在 `modelapiccpa` 这一层也只是继续**透传/重排**，不是在这里生成。

### 5. 对后续逆向优先级的直接影响

这轮之后，优先级需要再收一次：

#### 不能再优先盯的点

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` outer 的 `+0x98`

因为它是 closure capture 偏移，不是 request 字段本体。

#### 更值得继续打的点

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy.func1`
- `CodeAssistClient.GetChatMessage`
- `IntentHandler.requestIntent -> buildChatMessageRequest`

因为当前版本里，真正可能把 `trajectoryReference.step_index` 带入 `GetChatMessage` 主链的，是：

- `func1` 的解包/中间态构造
- 以及更上游的业务 request builder

## 附录 Q：2026-03-12 反编译 Round 409

这轮继续沿着：

- `GetChatMessageAsStreamingChatCompletionLegacy.func1`
  -> `CodeAssistClient.GetChatMessage`

往下追，拿到一条比上一轮更硬的主链结论：

### 1. `func1` 当前会直接把一颗已成型 request object 传给 `GetChatMessage`

在当前：

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy.func1` (`0x1014c4660`)

里，关键 callsite 是：

- `0x1014c48a4: bl 0x1014c6d10`

也就是：

- `CodeAssistClient.GetChatMessage`

当前 call 前寄存器准备是：

- `x0 = [sp + 0x230]`
- `x1 = [sp + 0x98]`
- `x2 = [sp + 0x210]`
- `x3 = [sp + 0x1d8]`

进入 `GetChatMessage(0x1014c6d10)` 后，当前汇编立刻把：

- `x3 -> [sp + 0x170]`

然后直接按对象方式解引用：

- `[x3 + 0x20]`
- `[x3 + 0x3c]`
- `[x3 + 0x40]`
- `[x3 + 0x50]`
- `[x3 + 0x58]`

这已经足够说明：

- `func1` 传给 `GetChatMessage` 的 `x3`
  **不是简单标量，也不是 outer 临时 capture 偏移**
- 它是一颗**已经成型的 request/config 对象**

### 2. 这颗 request object 不是在 legacy outer 里本地生成的

继续把这条值往回追：

- `func1` 开头从 `x26 + 0x80 / 0x88` 解包出这组值
- 其中传给 `GetChatMessage` 的那颗 `x3`
  来自：
  - `x26 + 0x88`

而 `x26` 是 outer closure env。

再往回看 outer：

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` (`0x1014c4380`)

里，对应 capture 的是：

- `[closure + 0x88] <- [sp + 0x30]`

再继续往回看：

- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy` (`0x101a43bb0`)

它在 call 前只是做栈槽重排：

- `[sp + 0x20] <- [caller sp + 0xf0]`
- `[sp + 0x30] <- [caller sp + 0x100]`
- `[sp + 0x40] <- [caller sp + 0x110]`

所以这轮可以更硬地写成：

- `legacy outer` 没有本地生成那颗 request object
- `modelapiccpa legacy` 也没有本地生成那颗 request object
- 这颗 request object 是**更上游 caller 已经构好后，通过 stack-passed tail args 透传下来的**

### 3. 这会直接改变上游 builder 的优先级判断

这一轮之后，当前版本里的优先级可以进一步收紧：

#### 基本可以排除为 request 主生产点

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy` outer
- `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy`

因为它们都只是在：

- capture
- 栈槽重排
- async launch

#### 更值得继续打的点

- `IntentHandler.requestIntent -> buildChatMessageRequest`
- 任何在进入 legacy / GetChatMessage 之前就已经持有这颗 request object 的业务 builder

因为当前版本里，真正“把 request 做出来”的动作，已经明显发生在：

- `legacy outer` 之前
- `modelapiccpa legacy` 之前

### 4. `GetChatMessage` 当前仍然是 consumer + async bridge，不是 step 生产公式本体

这轮顺手也再次确认了：

- `GetChatMessage(0x1014c6d10)` 末尾仍会组装一颗新的 closure/bridge 对象
- 结尾再次调用：
  - `0x10005bb00`

也就是说，当前版本里：

- `GetChatMessage`
  仍然更像 **consumer + async bridge**
- 真正的 `requestId.step` 生产公式，仍然更可能在：
  - 更上游 request builder
  - 或更下游 `GetChatMessage.func3 -> getStreamingTextCompletion -> BuildGenerateContentRequest`

而不是当前 `GetChatMessage` outer 本体。

## 附录 R：2026-03-12 反编译 Round 410

这轮回到：

- `IntentHandler.buildChatMessageRequest` (`0x101993420`)

把它当前版本的**返回对象前缀**看清楚了。

### 1. `buildChatMessageRequest` 当前确实会返回一颗 request-like 对象

在当前汇编窗口尾部，`buildChatMessageRequest` 会分配一颗对象并把它作为返回值：

- `0x1019937d0: adrp/add x0, 0x108526000 + 0x2e0`
- `0x101993818: stp x0, x4, [x3, #0x20]`
- `0x10199381c: mov x0, x3`
- `0x101993828: ret`

也就是说：

- 当前 `buildChatMessageRequest`
  最终确实返回了一颗业务 request-like 对象

### 2. 这颗返回对象在当前已检查窗口里，前缀字段已经被填了一部分

当前窗口里能直接看到的字段写入包括：

- `[ret + 0x40] <- [sp + 0x98]`
- `[ret + 0x58] <- *(handler->0x20 + 0x8)`（一个当前上下文相关的 `int/enum`）
- `[ret + 0x68] <- [sp + 0x80]`

而 `[sp + 0x80]` 前面又来自另一颗刚分配并填常量的对象：

- `0x1019936c4` 分配一颗 config-like 对象
- 其中能看到一组非常像 generation 参数的常量：
  - `0x400`
  - `200`
  - `50`
  - `1.0`

所以当前更稳的解释是：

- `buildChatMessageRequest`
  至少会把：
  - message/context 前缀
  - 某个 request mode / enum
  - 一颗 generation-config-like 对象
  塞进返回对象前半段

### 3. 但在当前已检查窗口里，仍然没有看到 `+0x98 trajectoryReference` 的显式写入

这一点很关键。

到目前为止，在 `buildChatMessageRequest(0x101993420)` 已检查的当前窗口内：

- **没有**看到清晰的：
  - `[ret + 0x98] <- ...`
- 也没有看到清晰的：
  - `CortexTrajectoryReference` 分配 + 填 `step_index`

所以现在对这条链更合理的解释是：

- `buildChatMessageRequest`
  负责构造 **request prefix / generation config / context**
- `trajectoryReference(+0x98)`
  更可能在：
  - 后续 augmentation 步骤
  - 或另一个更靠后的 builder / adapter
  中被补写

### 4. 这会进一步收窄后续逆向的真正目标

结合 Round 409：

- `legacy outer` 不是 request builder
- `func1` / `GetChatMessage` 都是在消费已成型 request
- `buildChatMessageRequest` 当前窗口只明显填了 request prefix

所以后续最值得打的点，已经进一步收窄成：

#### 方向 A

- `buildChatMessageRequest` 返回之后
- request 在进入 legacy / `GetChatMessage` 之前
- 哪一步把 `trajectoryReference(+0x98)` 补进去

#### 方向 B

- 是否存在另一颗专门的 request augmentor / prompt helper
- 负责把：
  - `prompt.GetTrajectoryReference`
  - `GetLastParentStepIndex`
  - `GetLastChatStartMetadata`
  这些结果并入 request 尾部

换句话说，这轮之后更不应该继续把精力放在：

- wrapper / bridge
- legacy outer
- `buildChatMessageRequest` 的前缀字段

而应该专门找：

- **request suffix augmentation**
- 尤其是 `trajectoryReference(+0x98)` 的补写点

## 附录 S：2026-03-12 反编译 Round 411

这轮终于拿到了一个真正接近闭环的 current 生产点：

- `prompt.GetTrajectoryReference`

在当前版本里，**生产用途的调用者不是 wrapper，而是**

- `google3/third_party/gemini_coder/framework/generator/generator.(*requestBuilder).buildRequest`

### 1. 当前 `prompt.GetTrajectoryReference` 只有两个直接调用者

通过直接扫描 Mach-O `BL` immediate 到：

- `0x1013eb6f0` (`prompt.GetTrajectoryReference`)

当前只命中两处：

1. `0x1013eba74`
   - `prompt.ShrinkPromptComponentsForTelemetry`
   - 明显属于 telemetry/shrink 路径
2. `0x1013fb358`
   - `generator.(*requestBuilder).buildRequest +0x858`
   - 明显属于主 request 构造路径

这使得当前版本的优先级一下子清楚了：

- telemetry 路径：`ShrinkPromptComponentsForTelemetry`
- **主生产路径：`requestBuilder.buildRequest`**

### 2. `requestBuilder.buildRequest` 当前会调用 `prompt.GetTrajectoryReference`

当前 callsite：

- `0x1013fb350: ldr x0, [sp, #0x1d0]`
- `0x1013fb354: ldr x1, [sp, #0x1d8]`
- `0x1013fb358: bl 0x1013eb6f0`

返回值随后被保存为：

- `[sp + 0x158]`

也就是：

- 当前 `requestBuilder.buildRequest`
  会真实调用 `prompt.GetTrajectoryReference(...)`
  来产出一颗 `trajectoryReference` 候选值

### 3. 更关键的是：这个返回值后面真的被写进 source object 的 `+0x70`

在同一函数后续窗口里：

- `0x1013fb3f4: ... f940afe7 ldr x7, [sp, #0x158]`
- `0x1013fb428: a9069c06 stp x6, x7, [x0, #0x68]`

也就是说：

- 当前返回对象的：
  - `+0x68 <- x6`
  - `+0x70 <- x7`

而这里的 `x7`，正是刚才 `prompt.GetTrajectoryReference(...)` 的结果。

这条链和之前已经拿到的 current 证据可以直接拼起来：

1. `requestBuilder.buildRequest`
   - 调 `prompt.GetTrajectoryReference(...)`
2. 返回值写到
   - `source object + 0x70`
3. `modelRequestToGetChatMessageRequest`
   - `source + 0x70 -> GetChatMessageRequest + 0x98`
4. `GetChatMessage`
   - 消费 `GetChatMessageRequest.trajectoryReference`

这已经说明：

- `trajectoryReference(+0x98)` 的主生产链，当前版本**不是猜的**
- 它的上游 builder 确实经过：
  - `prompt.GetTrajectoryReference`
  - `generator.requestBuilder.buildRequest`

### 4. 这轮之后，`requestId.step` 没闭环的点只剩一层

到这一步，真正没闭环的已经不再是：

- `trajectoryReference` 从哪里来

因为这个问题已经基本回答了：

- 它来自 `prompt.GetTrajectoryReference`
- 经 `requestBuilder.buildRequest` 写进 source object `+0x70`
- 后续再进 `GetChatMessageRequest(+0x98)`

剩下没闭环的只剩：

- **`prompt.GetTrajectoryReference` 内部到底如何决定 `step_index`**

也就是说，当前最值得继续打的目标已经收窄成：

1. `prompt.GetTrajectoryReference`
2. 它的输入：
   - `buildRequest` 传入的 `[sp + 0x1d0] / [sp + 0x1d8]`
3. 它内部与：
   - `GetLastParentStepIndex`
   - `GetLastChatStartMetadata`
   - `start_step_index / current_step_index`
   的关系

这一步如果再打穿，`requestId.step` 的静态公式就基本只剩最后一层。 

## 附录 T：2026-03-12 反编译 Round 412

这轮直接进了：

- `prompt.GetTrajectoryReference` (`0x1013eb6f0`)

结果比预期更有价值：它已经把 `trajectoryReference` 返回对象的核心字段布局露出来了。

### 1. 当前 `prompt.GetTrajectoryReference` 不是直接 `BL` 那几颗 helper

这轮先做了两件事：

1. 直接看 `0x1013eb6f0..0x1013ebc80` 的当前汇编
2. 扫这个函数范围内对：
   - `GetLastParentStepIndex`
   - `GetLastChatStartMetadata`
   - `FilterTrajectorySteps`
   的 direct `BL`

结果是：

- 当前 `prompt.GetTrajectoryReference` **没有** direct `BL` 到这些 helper
- 它用的是一组**函数指针 / interface slot**：
  - `context + 0x88`
  - `context + 0x110`
  - `context + 0x130`
  - `context + 0x138`

所以当前版本的真实形态更像：

- `prompt.GetTrajectoryReference`
  通过一颗 context/provider 接口取：
  - step
  - previous/parent-related index
  - trajectory id
  - trajectory type

而不是自己直接 `BL` 静态 helper。

### 2. 当前返回对象的布局已经能读出来

在 `prompt.GetTrajectoryReference` 里：

- 先调用 `context + 0x130`
  - 返回值被存到：
    - `[sp + 0x40]`
    - `[sp + 0x30]`
- 再调用 `context + 0x138`
  - 返回 `w0` 存到：
    - `[sp + 0x2c]`
- 再调用 `context + 0x88`
  - 返回 `w0` 存到：
    - `[sp + 0x38]`
- 如果这个值 `> 0`
  - 就继续调用 `context + 0x110`，传入：
    - `current_step - 1`
  - 然后取返回对象的：
    - `[ret + 0x8]`
  - 存到：
    - `[sp + 0x28]`

最后分配一颗对象，并写：

- `[ret + 0x08] <- [sp + 0x40]`
- `[ret + 0x10] <- [sp + 0x30]`
- `[ret + 0x18] <- [sp + 0x2c]`
- `[ret + 0x1c] <- [sp + 0x38]`
- `[ret + 0x20] <- [sp + 0x28]`

这已经足够说明当前 `trajectoryReference` 返回对象的核心布局是：

1. `+0x08/+0x10`
   - 一对明显像 `trajectory_id` 的 string 头
2. `+0x18`
   - 一个 `int/enum`
3. `+0x1c`
   - 当前 step-like 值
4. `+0x20`
   - 一个与 `current_step - 1` 派生查询相关的第二个 step-like 值

### 3. `+0x1c` 现在已经高度像 `requestId` 的第四段来源

结合前面已经闭环的链：

- `requestBuilder.buildRequest`
  -> `prompt.GetTrajectoryReference`
  -> `source + 0x70`
  -> `GetChatMessageRequest + 0x98`
  -> `StreamGenerateContent` 读取 `trajectoryReference.step_index(+0x1c)`

再看这一轮：

- `prompt.GetTrajectoryReference`
  明确把一颗“当前 step-like 值”写到：
  - `ret + 0x1c`

所以当前已经可以把这条链写得更硬：

- **`requestId` 第四段的直接来源，高度就是 `prompt.GetTrajectoryReference` 返回对象的 `+0x1c`**

### 4. `+0x20` 更像上一层/父层相关 index，而不是 requestId 第四段本体

这轮最有价值的细节之一是：

- `ret + 0x20`
  来自：
  - `context + 0x110(current_step - 1)`
  - 再取返回对象的 `+0x8`

这说明它不是“当前 step”本体，而更像：

- 上一个 step 派生值
- parent-step 相关 index
- 或某种 start/anchor 边界 index

因此当前更合理的判断是：

- `+0x1c`：当前 `requestId.step`
- `+0x20`：parent/start/anchor 类辅助 index

### 5. 这轮之后，静态未闭环的点只剩最后一个接口实现

到这一步，真正没闭环的已经只剩：

- `context + 0x88`
  到底是哪一个具体实现，怎样算出 `current_step`
- `context + 0x110`
  到底是哪一个具体实现，怎样给出上一层/父层 index

也就是说，后续如果继续打，最值钱的目标已经只剩：

1. `prompt.GetTrajectoryReference` 的 **context/provider 实现类型**
2. 它的：
   - `+0x88`
   - `+0x110`
   两个 slot 的真实实现

如果把这两个 slot 对到具体实现函数，`requestId.step` 的静态生产链就基本闭环了。

## 附录 U：2026-03-12 反编译 Round 413

这轮继续沿着：

- `generator.(*requestBuilder).buildRequest`

向上追，结果把 `prompt.GetTrajectoryReference` 背后的 provider/context 再收窄了一层。

### 1. `requestBuilder.buildRequest` 当前只有一个 direct caller

通过直接扫描 Mach-O `BL` 到：

- `0x1013fab00` (`generator.(*requestBuilder).buildRequest`)

当前只命中一处：

- `0x1013f8e30`
  - `google3/third_party/gemini_coder/framework/generator/generator.(*PlannerGenerator).generateWithAPIRetry +0x200`

这说明当前版本里：

- `buildRequest`
  的直接业务入口，已经收窄到
  - **`PlannerGenerator.generateWithAPIRetry`**

### 2. 传给 `buildRequest` 的 `x3/x4` 不是原样上游参数，而是先经一层虚调用产出的

在这个 current callsite 前，关键窗口是：

- `0x1013f8dfc: ldr x1, [x3, #0x40]`
- `0x1013f8e00: mov x0, x4`
- `0x1013f8e04: blr x1`
- `0x1013f8e08: str x0, [sp + 0x58]`
- `0x1013f8e0c: str x1, [sp + 0xc8]`

然后在真正调用 `buildRequest` 前：

- `x3 <- x0`（刚才这次虚调用的返回值 1）
- `x4 <- x1`（刚才这次虚调用的返回值 2）

也就是：

- `PlannerGenerator.generateWithAPIRetry`
  **先通过 `[orig_x3 + 0x40](orig_x4)` 产出一对值**
- 再把这对值作为：
  - `buildRequest` 的 `x3/x4`

### 3. 这意味着 `prompt.GetTrajectoryReference` 的 provider/context 已经定位到 PlannerGenerator 线上的一颗工厂/adapter

结合前一轮：

- `buildRequest`
  直接把自己的 `x3/x4`
  传给：
  - `prompt.GetTrajectoryReference`

而这轮又确认：

- `buildRequest.x3/x4`
  来自：
  - `PlannerGenerator.generateWithAPIRetry`
  - 里的一次虚调用 `[orig_x3 + 0x40](orig_x4)`

所以现在可以更明确地写成：

- `prompt.GetTrajectoryReference`
  背后的 provider/context
  **不是 requestBuilder 自己凭空造的**
- 它来自：
  - **`PlannerGenerator.generateWithAPIRetry` 线上一颗工厂/adapter 返回值**

### 4. 当前静态链已经推进到这里

到 Round 413 为止，更稳的静态生产链已经是：

1. `PlannerGenerator.generateWithAPIRetry`
2. 虚调用 `[orig_x3 + 0x40](orig_x4)` 产出 provider/context
3. `requestBuilder.buildRequest`
4. `prompt.GetTrajectoryReference(provider, ...)`
5. `source + 0x70`
6. `GetChatMessageRequest + 0x98`
7. `StreamGenerateContent` 读取 `trajectoryReference(+0x1c)`

### 5. 下一步最值钱的目标

这一轮之后，剩余最值钱的逆向目标已经再次收窄：

1. `PlannerGenerator.generateWithAPIRetry` 里：
   - `[orig_x3 + 0x40]`
   这颗 slot 的具体实现是谁
2. 这个返回值类型里：
   - `+0x88`
   - `+0x110`
   两个 slot 的具体实现是谁

如果把这两层再打穿，`requestId.step` 的静态生产链就不只是“字段级闭环”，而会进入**具体实现闭环**。

## 附录 W：2026-03-12 反编译 Round 415

这轮拿到的不是新的 call chain，而是更关键的 **method-table 级证据**。

### 1. `generateWithAPIRetry` 里的 `[orig_x3 + 0x40]`，当前高度就是 `GetTrajectorySnapshot`

此前在：

- `PlannerGenerator.generateWithAPIRetry`

里，我们已经拿到：

- `ldr x1, [orig_x3, #0x40]`
- `mov x0, orig_x4`
- `blr x1`

这轮直接去 rodata 里反查方法表，命中了：

- `0x107e1c5b0`

其布局是：

- `+0x18` `(*CascadeWrapper).AddGeneratorMetadata`
- `+0x20` `(*CascadeWrapper).Close`
- `+0x28` `(*CascadeWrapper).GetConversationID`
- `+0x30` `(*CascadeWrapper).GetStepSnapshot`
- `+0x38` `(*CascadeWrapper).GetTrajectoryID`
- **`+0x40` `(*CascadeWrapper).GetTrajectorySnapshot`**
- `+0x48` `(*CascadeWrapper).NumGeneratorMetadata`
- `+0x50` `(*CascadeWrapper).NumSteps`
- ...

因此，这轮可以把此前那颗“神秘 slot”显著收紧成：

- **`[orig_x3 + 0x40]` 当前高度就是 `GetTrajectorySnapshot`**

也就是说，`generateWithAPIRetry` 在 current binary 里，很可能是在对一颗

- `CascadeWrapper`-like executor/trajectory interface

调用：

- `GetTrajectorySnapshot`

来得到传给 `buildRequest -> prompt.GetTrajectoryReference` 的 trajectory provider/context。

### 2. `prompt.GetTrajectoryReference` 背后的 provider 方法表，与 `protoTrajectory` 偏移对齐得非常紧

这轮还直接 dump 了另一张 rodata 方法表：

- `0x107e7d3c0`

它对应的方法序列是：

- `+0x88` `(*protoTrajectory).NumSteps`
- `+0x90` `(*protoTrajectory).ParentReference`
- ...
- **`+0x110` `(*protoTrajectory).Step`**
- ...
- **`+0x130` `(*protoTrajectory).TrajectoryID`**
- **`+0x138` `(*protoTrajectory).TrajectoryType`**

而前一轮从 `prompt.GetTrajectoryReference` 当前汇编里已经读出：

- `context + 0x88` -> 当前 step 数
- `context + 0x110(step-1)` -> 取上一个 step 对象，再读 `+0x8`
- `context + 0x130` -> trajectory id
- `context + 0x138` -> trajectory type

这两组偏移现在是**一一对齐**的。

### 3. 因此，当前最稳的实现级推断已经变成

这轮之后，可以把当前版本链路写得更硬：

1. `PlannerGenerator.generateWithAPIRetry`
2. 对一颗 `CascadeWrapper`-like 接口调用：
   - `GetTrajectorySnapshot`（`+0x40` slot）
3. 返回一颗 **`protoTrajectory`-like trajectory interface**
4. `requestBuilder.buildRequest`
5. `prompt.GetTrajectoryReference`
   - `+0x88 -> NumSteps`
   - `+0x110 -> Step`
   - `+0x130 -> TrajectoryID`
   - `+0x138 -> TrajectoryType`
6. 产出 `CortexTrajectoryReference`
7. 写入 `source + 0x70`
8. 再进入 `GetChatMessageRequest + 0x98`

### 4. 这里仍然要保持一个边界

这轮的 strongest claim 是：

- **offset-to-method alignment 非常强**

但我还没有拿到一条“`GetTrajectorySnapshot` 当前实现显式返回 `0x107e7d3c0` 这张 itab”的直接写点。

所以最严谨的表述应该是：

- `orig_x3 + 0x40 == GetTrajectorySnapshot`
  这个结论已经很硬
- `prompt.GetTrajectoryReference` 的 provider/context
  **高度像** `protoTrajectory` 接口
  这是当前 method-table alignment 支持下的强推断

### 5. 这轮之后，剩余未闭环点继续缩小

到这一步，真正还没完全实现级闭环的，只剩：

1. `GetTrajectorySnapshot` 当前实现返回的具体接口对
   - 是否就是 `0x107e7d3c0` / `*protoTrajectory`
2. `prompt.GetTrajectoryReference`
   里 `Step(step-1)` 返回对象的 `+0x8`
   到底代表：
   - parent step index
   - current planner boundary
   - 还是某个被过滤后的 source step index

但对于 `requestId.step` 主问题来说，这轮已经把最关键的三点基本钉住了：

- snapshot 来源：`GetTrajectorySnapshot`
- provider 形态：`protoTrajectory`-like interface
- `requestId.step` 直接字段：`trajectoryReference + 0x1c`

## 附录 X：2026-03-12 反编译 Round 416

这轮把前一轮的“强推断”进一步压成了更清晰的三段式方法表证据。

### 1. `orig_x3 / orig_x4` 当前最像一颗 executor/trajectory interface 对

在：

- `PlannerGenerator.generateWithAPIRetry`

里，先做的是：

- `ldr x1, [orig_x3, #0x40]`
- `mov x0, orig_x4`
- `blr x1`

如果把当前 rodata 表：

- `0x107e1c5b0`

视作一张 itab / method table，那么它正好对上：

- `+0x30` `(*CascadeWrapper).GetStepSnapshot`
- `+0x38` `(*CascadeWrapper).GetTrajectoryID`
- **`+0x40` `(*CascadeWrapper).GetTrajectorySnapshot`**
- `+0x50` `(*CascadeWrapper).NumSteps`

这说明：

- `orig_x3 / orig_x4`
  当前最像一颗
  - **`CascadeWrapper`-like executor interface 对**

### 2. `GetTrajectorySnapshot` 返回的 provider/context 与 `protoTrajectory` 方法表偏移一一对上

另一张当前 rodata 表：

- `0x107e7d3c0`

如果把它看成 header 开始地址，那么可以直接得到：

- `+0x88` `(*protoTrajectory).NumSteps`
- `+0x110` `(*protoTrajectory).Step`
- `+0x130` `(*protoTrajectory).TrajectoryID`
- `+0x138` `(*protoTrajectory).TrajectoryType`

而这正好和 `prompt.GetTrajectoryReference` 当前汇编读取的四个 slot 完全同位：

- `context + 0x88`
- `context + 0x110`
- `context + 0x130`
- `context + 0x138`

所以这轮之后，可以把 provider/context 再写得更明确：

- 它不只是“protoTrajectory-like”
- 而是**非常像一颗以 `*trajectory.protoTrajectory` 为具体实现的 trajectory interface 对**

### 3. 现在 `requestId.step` 的静态来源链已经可以写成近乎实现级

到 Round 416 为止，最稳的写法已经是：

1. `PlannerGenerator.generateWithModelOutputRetry`
   - 原样透传 `x3/x4`
2. `PlannerGenerator.generateWithAPIRetry`
   - 对 `CascadeWrapper`-like 接口调：
     - `GetTrajectorySnapshot` (`+0x40`)
3. 返回一颗 `protoTrajectory`-like trajectory interface 对
4. `requestBuilder.buildRequest`
5. `prompt.GetTrajectoryReference`
   - `+0x88 -> NumSteps`
   - `+0x110 -> Step`
   - `+0x130 -> TrajectoryID`
   - `+0x138 -> TrajectoryType`
6. 构造 `CortexTrajectoryReference`
7. 其：
   - `+0x1c = current step-like value`
8. 最终进入：
   - `source + 0x70`
   - `GetChatMessageRequest + 0x98`
   - `requestId` 第四段

### 4. 还没百分百闭死的最后一个局部点

当前剩下的最后一个局部不确定点已经很小：

- `prompt.GetTrajectoryReference`
  在调用 `Step(step-1)` 后，
  读取返回对象的：
  - `+0x8`

这颗值现在更像：

- parent/source step index
- 或某种 step-wrapper 的 index 字段

但它影响的是：

- `trajectoryReference + 0x20`

而不是：

- `trajectoryReference + 0x1c`

所以对主问题来说，这轮已经足够把：

- **`requestId.step` 的主静态来源**

压到“近乎实现级闭环”。

## 附录 Y：2026-03-12 反编译 Round 417

这轮专门把最后那个局部点补掉了：

- `prompt.GetTrajectoryReference`
  在 `Step(step-1)` 之后读取返回对象的：
  - `+0x8`

这颗值现在已经有一个明显更强的候选类型。

### 1. `protoTrajectory.Step` 当前只是直接从 step slice 里取元素

当前：

- `(*protoTrajectory).Step` (`0x100986380`)

汇编非常干净：

- 先从底层对象取：
  - `steps` slice pointer / len
- 然后直接：
  - `ldr x0, [slice + idx*8]`

也就是说：

- `Step(i)` 当前并不再包一层新对象
- 它直接返回底层 step slice 的元素指针

### 2. 候选 `GetStepIndex` getter 里，只有 `CortexStepUpdate` 读的是 `+0x8`

这轮直接比了几个真实 getter 的汇编偏移：

- `(*CortexTrajectoryStepWithIndex).GetStepIndex`
  - 读 `+0x10`
- `(*SourceTrajectoryStepInfo).GetStepIndex`
  - 读 `+0x18`
- `(*CascadeUserInteraction).GetStepIndex`
  - 读 `+0x18`
- `(*CortexTrajectoryReference).GetStepIndex`
  - 读 `+0x1c`
- **`(*CortexStepUpdate).GetStepIndex`**
  - **读 `+0x8`**

而 `prompt.GetTrajectoryReference` 当前在：

- `Step(step-1)` 返回非空后
- 直接读取：
  - `[ret + 0x8]`

因此现在最强的对象级对位是：

- `Step(step-1)` 返回的对象
  **高度像 `CortexStepUpdate`-like wrapper**

### 3. 这会把 `trajectoryReference + 0x20` 的语义继续收紧

结合前几轮：

- `trajectoryReference + 0x1c`
  是当前 `requestId.step`
- `trajectoryReference + 0x20`
  来自：
  - `Step(current_step - 1)`
  - 再读返回对象的 `+0x8`

而这一轮又表明：

- `+0x8`
  最像 `CortexStepUpdate.GetStepIndex`

所以现在更稳的解释已经变成：

- `trajectoryReference + 0x20`
  **高度像上一条 `CortexStepUpdate` 的 step index**

也就是说，它更像：

- previous step index
- previous visible/update step index

而不是：

- trajectory type
- metadata index
- 或 source-trajectory reference 本体

### 4. 对主问题的最终影响

这轮之后，关于 `requestId.step` 主问题，已经可以非常明确地分开写：

- `trajectoryReference + 0x1c`
  - 当前 step
  - 直接进入 `requestId` 第四段
- `trajectoryReference + 0x20`
  - 上一条 `CortexStepUpdate`-like step index
  - 是辅助锚点，不是 `requestId` 第四段本体

所以到 Round 417 为止，`requestId.step` 的静态生产链已经基本可以视为闭环：

1. `CascadeWrapper.GetTrajectorySnapshot`
2. `protoTrajectory`-like snapshot
3. `prompt.GetTrajectoryReference`
4. `trajectoryReference + 0x1c`
5. `GetChatMessageRequest + 0x98`
6. `requestId` 第四段

## 附录 V：2026-03-12 反编译 Round 414

这轮把 `PlannerGenerator` 线上再往上抬了一层，目的是确认：

- 传给 provider 工厂的那对 `orig_x3 / orig_x4`

是不是在中间层又被改写过。

### 1. `generateWithAPIRetry` 的上游 current direct caller 是 `generateWithModelOutputRetry`

当前 direct `BL` 到：

- `0x1013f8c30`
  (`google3/third_party/gemini_coder/framework/generator/generator.(*PlannerGenerator).generateWithAPIRetry`)

只命中一处：

- `0x1013f8658`
  - `google3/third_party/gemini_coder/framework/generator/generator.(*PlannerGenerator).generateWithModelOutputRetry +0xe8`

### 2. 这一层没有改写 provider 工厂输入，`x3/x4` 是原样透传

在当前 callsite 前，寄存器准备非常直接：

- `x0 = x1`
- `x1 = [sp + 0x100]`
- `x2 = [sp + 0x108]`
- `x3 = [sp + 0x110]`
- `x4 = [sp + 0x118]`
- `x6 = [sp + 0x120]`

然后直接：

- `bl 0x1013f8c30`

也就是说：

- `generateWithModelOutputRetry`
  当前没有再包一层新的 provider/context
- 它把自己的：
  - `x3`
  - `x4`
  - `x6`
  原样透传给：
  - `generateWithAPIRetry`

### 3. 这会把“provider 工厂”的真实来源继续固定在更上游

结合 Round 413：

- `generateWithAPIRetry`
  里会执行：
  - `[orig_x3 + 0x40](orig_x4)`
  产出 `buildRequest.x3/x4`

而这一轮又确认：

- `generateWithModelOutputRetry`
  并没有改写这对 `orig_x3/x4`

所以现在可以更稳地写成：

- `prompt.GetTrajectoryReference` 背后的 provider 工厂输入
  **至少在**
  - `generateWithModelOutputRetry`
  这一层还是原样透传的

### 4. 当前版本在这之上没有 direct `BL` 命中

这轮顺手继续扫了 current direct caller 到：

- `generateWithModelOutputRetry` (`0x1013f8580`)

结果是：

- `0` 个 direct `BL` 命中

这通常意味着当前版本在这一层之上，更可能已经进入：

- interface dispatch
- closure
- 或其它间接调用链

所以继续往上打，收益最高的方向不再是纯 direct-call 搜索，而是：

1. 回到 `generateWithAPIRetry`
2. 直接识别：
   - `orig_x3`
   - `[orig_x3 + 0x40]`
   这一颗 slot 的具体实现类型

## 附录 O：2026-03-12 反编译 Round 406

这轮继续按“更像 request 生产层”的方向打，拿到了一条 current direct business call，足够把优先级进一步压实。

### 1. `IntentHandler.requestIntent -> buildChatMessageRequest` 已在当前版本直接命中

对 current binary 直接搜：

- `bl 0x101993420`

当前命中是：

- `0x1019938b4`

该地址所属函数当前已能直接对齐为：

- `cortex.handlers.(*IntentHandler).requestIntent` (`0x101993860`)

也就是说，当前版本里：

- **`requestIntent -> buildChatMessageRequest`**

是一条真实的 direct business call，不是只停在旧轮次或 descriptor 推断里的“可能路径”。

### 2. 这让 `IntentHandler` 线的优先级明显高于 legacy/adapter 线

结合前几轮：

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`
  当前 direct caller 只有 `modelapiccpa.(*Client).GetChatMessageAsStreamingChatCompletionLegacy`
- `ApiServerClient*` 这几层又都已被排成 wrapper / dispatch / bridge

而现在：

- `IntentHandler.buildChatMessageRequest`
  有 current direct business caller `requestIntent`

因此当前更稳的优先级排序已经可以写死为：

#### 更值得继续深挖

- `IntentHandler.requestIntent`
- `IntentHandler.buildChatMessageRequest`

#### 次优先 / 作为对照样本

- `CodeAssistClient.GetChatMessageAsStreamingChatCompletionLegacy`
- `mquery.SubmitExternalCompletionRequest`
- `CheckpointHandler.buildChatMessageRequestForCheckpoint`

#### 降级为 adapter / wrapper

- `modelapiccpa.*`
- `ApiServerClient*`

### 3. Round 406 后的下一刀

如果继续，最值得打的就非常明确了：

- **直接围绕 `IntentHandler.requestIntent` 与 `buildChatMessageRequest`**
- 去查当前版本里：
  - 是否显式构造 `CortexTrajectoryReference`
  - 是否写 `GetChatMessageRequest(+0x98)`
  - 或是否把某颗现成 `trajectoryReference` 从上游 intent/request 里透传下来
