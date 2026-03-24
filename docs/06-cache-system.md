# 缓存系统

## 5 个缓存 TTL 表（统一 5 分钟）

| 缓存 | 刷新方法 | TTL |
|------|---------|-----|
| fetchAvailableModels | **POST** :fetchAvailableModels（含 project 请求体） | 300s |
| fetchPeopleInfo | GET | 300s |
| fetchUserInfo | **POST** :fetchUserInfo（2026-03-12 live 样本请求体为 `{}`；`{"project":"..."}` 仅保留为历史 startup-style 形态） | 300s |
| fetchLoadCodeAssistResponse | POST :loadCodeAssist | 300s |
| fetchAdminControls | **POST** :fetchAdminControls（body=`{"project":"..."}`） | 300s |

## NewCodeAssistClient — 5 个缓存实例

`NewCodeAssistClient` (0x1014e2230, 976B) 是客户端初始化函数，创建了 5 个带缓存的后端数据源：

| 缓存 | Fetch 方法 | TTL | 说明 |
|------|-----------|-----|------|
| 可用模型 | `fetchAvailableModels` | 300s (5min) | 可用模型列表（**POST**，含 project） |
| 用户信息 | `fetchPeopleInfo` | 300s (5min) | Google People API 信息 |
| 用户详情 | `fetchUserInfo` | 300s (5min) | Jetski 用户信息 |
| CodeAssist 配置 | `fetchLoadCodeAssistResponse` | 300s (5min) | 初始化握手，获取 user_tier_id |
| 管理控制 | `fetchAdminControls` | 300s (5min) | 管理策略和限制 |

**所有缓存 TTL 均为 `300000000000` 纳秒 = 5 分钟，是硬编码常量。**

## 五个客户端缓存系统详情

所有缓存 TTL = 5 分钟，token 变更时通过 `onTokenChanged` 全部刷新：

| 缓存 | 响应类型 | 关键字段 | 风控意义 |
|------|---------|---------|---------|
| fetchAdminControls | FetchAdminControlsResponse | 静态 schema 为 13 个策略开关；2026-03-12 live 样本响应体为 `{}` | 服务端策略推送 |
| fetchLoadCodeAssistResponse | LoadCodeAssistResponse | tiers, project, release_channel | 认证与分层 |
| fetchUserInfo | FetchUserInfoResponse | user_settings, user_tags, region_code | 用户上下文 |
| fetchAvailableModels | FetchAvailableModelsResponse | 10 类 model IDs | 模型控制 |
| fetchPeopleInfo | peopleAPIUserInfo | Google People API 数据 | 身份关联 |

---

## Cache.Get — 三态缓存状态机

`Cache.Get` (0x1014f89d0, 604B) 是 codeassistclient 的核心缓存读取函数。ARM64 反汇编揭示了一个**三态状态机**：

```
Cache.Get(self, fetchFunc, ctx...) → (value, error_iface, error_data)

1. atomic.Load(self+0x10)  → cachedEntry 指针（ldar 指令，acquire 语义）
2. if cachedEntry == nil:
     → "Cache(%s): Cache miss, forcing refresh"
     → 调用 forceRefresh()（阻塞）
     → 返回 forceRefresh 结果

3. elapsed = time.Since(cachedEntry.timestamp)
   ttl = self.TTL  (offset +0x28)
   if elapsed < ttl:
     → "Cache(%s): Returning fresh value from cache"
     → 直接返回 cachedEntry.value

4. if elapsed >= ttl:
     → "Cache(%s): Returning stale value from cache, triggering background refresh"
     → 调用 backgroundRefresh()（异步）
     → 返回 stale cachedEntry.value（不等待刷新完成）
```

| 状态 | 条件 | 行为 |
|------|------|------|
| **MISS** | cachedEntry == nil | forceRefresh 阻塞，返回新数据 |
| **FRESH** | elapsed < ttl | 直接返回缓存值 |
| **STALE** | elapsed >= ttl | 返回旧值 + 后台异步 backgroundRefresh |

**关键行为：** 过期数据仍然返回，后台异步刷新。2API 可以安全地缓存这些数据 5 分钟，且在 TTL 到期后的短窗口内仍可使用旧数据。

---

## backgroundRefresh (0x1014f8c10, 160B)

- 创建闭包对象（`runtime.newobject`）
- 闭包引用 Cache 指针 + fetch 函数
- 通过 `runtime.newproc`（go 关键字）**异步**启动 goroutine
- 非阻塞：立即返回，刷新在后台进行

### backgroundRefresh.func1 (0x1014f8cb0, 188B)

实际在 goroutine 中执行的刷新逻辑：
1. 调用 `forceRefresh()` 获取新数据
2. 如果成功：原子替换 `cachedEntry`
3. 如果失败：记录日志 `"Failed to refresh cache in background: %v"`
4. 即使刷新失败，旧的缓存数据**依然保留**在 `cachedEntry` 中

---

## forceRefresh (0x1014f8d70, 272B)

- 使用 `sync.Mutex`（Cache+0x18）确保互斥
- 使用 `sync.Once.Do` 模式命名：`"refresh-%s"` format
- 调用 fetch 函数（通过 vtable 调用）
- 成功时：`atomic.CompareAndSwap` 替换 cachedEntry（只在值未被其他 goroutine 更新时替换）
- 返回 `(value, error_interface, error_data)`

---

## ClearAndRefresh (0x1014f8970, 96B)

```
ClearAndRefresh(self, fetchFunc):
  1. ldrsb x27, [x0]     // 读取 enabled flag
  2. add x0, x0, #0x10   // 指向 atomic.Pointer
  3. mov x1, xzr          // nil
  4. bl atomic.Store       // 原子存储 nil → 清空缓存
  5. bl backgroundRefresh  // 启动异步刷新
```

**效果：** 缓存立即置 nil，下一个 `Cache.Get` 调用将进入 "cache miss" 路径并阻塞等待 `forceRefresh`。

---

## cachedEntry 结构体

```
offset 0x00: *T          缓存的值指针
offset 0x08: int64       time.Time.wall（存储时间戳）
offset 0x10: int64       time.Time.ext
offset 0x18: *Location   time.Time.loc
```

## Cache 结构体内存布局

```
offset 0x00: bool        enabled flag（ldrsb 读取）
offset 0x08: (padding)
offset 0x10: atomic.Pointer[cachedEntry]  原子指针（ldar/stlr 访问）
offset 0x18: sync.Mutex  forceRefresh 互斥锁
offset 0x28: int64       TTL（纳秒），硬编码 300000000000 = 5 分钟
offset 0x30: func        fetch 回调函数引用
```

---

## onTokenChanged — Token 变更时全缓存刷新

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

## fetchAvailableModels 重大修正：POST 而非 GET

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

`fetchAvailableModels` 使用 **POST**，不是 GET。

请求体包含 `project (= cloudaicompanion_project)`，序列化后为：

`fetchAntigravityModelsUpstream(...)` 的历史 startup-style 形态是 `POST /v1internal:fetchAvailableModels` + `{"project":"<project-id>"}`；但 2026-03-12 live 还抓到了极简 `antigravity/...` surface，不应再默认带 `X-Goog-User-Project / x-goog-request-params`。
```json
{"project":"<project-id>"}
```

---

## 补充：Prompt Cache / 累计上下文缓存

上面的 5 个 300 秒缓存是 **client 侧 TTL 缓存**；prompt cache 是另一条链。

- **当前 1.20.5 live 基线：** `streamGenerateContent` 请求体**没有** `cacheRequestOptions / systemPromptCache / cacheBreakpoints`；缓存命中信息直接出现在 SSE `usageMetadata.cachedContentTokenCount`。
- `recordTrajectoryAnalytics` 才是当前 live 里承载 `cacheBreakpoints / systemPromptCache / latestStableMessageIndex / lastCacheIndex` 的上报位置；它描述的是**事后轨迹元数据**，不是请求体控制位。
- `generator.setCacheBreakpoint`、`PromptCacheOptions`、`GetChatMessageRequest.system_prompt_cache_options`、`GetStreamingModelAPITextCompletionRequest.system_prompt_cache_options` 这些内容仍然有**静态逆向价值**，因为它们说明二进制里存在更细的缓存 schema/能力面。
- 但在没有新的 live 正证据前，这些静态字段只能保留为 **schema 候选 / 内部对象能力**，不能再指导 2API 在当前主链请求体里主动注入 `cacheRequestOptions`。
- 因此，仓内 `addPromptCacheFields()` 这类兼容注入应视为**历史/实验性兼容实现**，不再等价于“对齐当前官方 live 行为”。
- `TabChatResponse` 只包 `api_server_pb.GetChatMessageResponse`，不直接携带 `ChatStartMetadata`；response 侧缓存元数据挂在 `cortex_pb.CortexStepGeneratorMetadata.chat_model -> ChatModelMetadata.chat_start_metadata`。
- `ChatStartMetadata` 对外层 transport 的挂载路径是：`gemini_coder.Trajectory.generator_metadata = 3` → `GeneratorMetadatasUpdate.generator_metadatas = 2` → `TrajectoryUpdate.generator_metadatas_update = 2` → `AgentStateUpdate.main_trajectory_update = 7` → `StreamAgentStateUpdatesResponse.update = 1`。
- `RecordContextRefreshRequest`、`RecordPinnedContextRequest`、`RecordContextToPromptRequest` 属于上下文模块审计请求体，不属于 prompt cache 控制位。
- 又把 `RecordPinnedContext` 的结构细节补了一层：`api_server_pb.RecordPinnedContextRequest.GetScope` 直接读 `+0x10`，`GetPreviousScope` 直接读 `+0x18`；而 `context_module_pb.PersistentContextModuleState.GetPinnedContextScope` 也直接读 `+0x10`。配套地，`context_module_pb.ContextChangePinnedContext` 的 oneof 头在 `+0x08..+0x18`：`GetPinnedScope` 仅在 tag 为 `PTR_DAT_1079651c0` 时返回 `+0x10` payload，`GetMentionedScope` 则要求 tag 为 `PTR_DAT_1079651e0`。因此当前更稳的静态描述是：`RecordPinnedContextRequest.scope/previous_scope` 承载的是**完整 `ContextScope` 指针槽位**，而 `pinned_scope` / `mentioned_scope` 是 `ContextChangePinnedContext` 上的 two-branch oneof，不是两个永远同时存在的平铺字段。
- 把“聊天上下文刷新”本身也静态钉到函数级：`ContextModule.RefreshContextForChatCompletions` (`0x10151cce0`) 只是把 `ContextUseCase=5` 透传给 `completionRefreshContextHelper`；后者 (`0x10151bee0`) 当前可见调用链是 `proto.Clone -> document.UntrustedDocumentAndPositionFromProto -> shared.BuildQueriesFromDocument -> model_config.GetModelInfoFromNameWithFallback -> llm.GetActiveDocumentPrompts`。也就是说，聊天上下文这条输入主链目前来自 **active document / 派生查询 / model info / active-document prompts**，不是 request 顶层 cache schema。
- 同一轮里，`getChatMessageLocal` 还能静态闭环到 `GetModelInfoFromKeyWithFallback -> BYOM guard(model=0x146) -> GetToolFormatter -> UpdateGetChatMessageRequestWithToolFormatter(...) -> errgroup + channel` 的流桥接；而 `requestBuilder.buildRequest` / `IntentHandler.buildChatMessageRequest` 里可见的高偏移操作仍主要是对中间消息对象 `+0x88/+0x90` 的清零，不是把 `systemPromptCacheOptions` 正向写进 request 顶层。因此 2API 目前仍不应把“上下文刷新审计”“message 级 prompt cache”“request 顶层 systemPromptCacheOptions”混成一回事。
- `GetCurrentContextModuleResultsForChatMessages` (`0x10151e290`) 对“入 prompt 的上下文来源”也已收紧：它会先把 **7 个原始 `CodeContextSource` 枚举值** `[3,5,4,1,2,7,10]` 压到栈上，再以 `len=7` 的切片形式传给 `relevance.GetSortedCodeContextItems(...)`。结合 `context_scope.proto` descriptor，这 7 个值现已可还原为 `IMPORT / LAST_ACTIVE_DOC / LOCAL_DIRECTORY / OPEN_DOCS / SEARCH_RESULT / PINNED_CONTEXT / COMMIT_GRAPH`。因此当前更稳的说法是：聊天上下文排序前确实存在一组固定的 source allowlist，而不是对所有来源无差别放行。
- 同一条链上，`relevance.GetSortedCodeContextItems` (`0x1015019b0`) 已可见直接调用 `shared.ReorderCCIsWithPinnedProportion(..., 0.5)`；随后它会把重排后的元素当作 **pair 对象** 处理：`GetSortedCodeContextItems.func1` (`0x1015020e0`) 直接用 `pair[+0x10][+0x38]` 的 float 作为排序键，而主循环最终又把 `pair[+0x08]` 与 `pair[+0x10]` 分别 unzip 到两个并行切片里返回。调用方 `GetCurrentContextModuleResultsForChatMessages` 在拿到这两个切片后，还会显式检查 `len(sorted_ccis) == len(retrieval_metadata)`，随后才调用 `ConstructCciWithSubrangeWithRetrievalMetadata(...)`。这说明 `retrieved_code_context_item_metadata` 在 **排序/重排阶段** 就已经与 CCI 成对存在；`ConstructCciWithSubrangeWithRetrievalMetadata` 本身更像“给 CCI 加 subrange 后再 zip 上现成 metadata”，不是在那里临时逐字段拼 metadata。
- `shared.(*ContextModuleState).GetCodeContextItemsForSources` (`0x100af9dc0`) 把 `RetrievedCodeContextItemMetadata` 的几个字段来源补实了：函数会按 source allowlist 去查 `ContextModuleState` 内部的 `source -> CCI bucket` 映射，先把每个 source 桶中的 CCI 拉平成临时切片，再按 `shared.GetNodePath(cci)` 做二次聚合。首次见到某个 node path 时会创建 `{cci, metadata}` pair，把 `metadata.context_type` 直接写成 `cci[+0x78]`，并把 `runtime_makemap_small()` 的结果直接写到 `metadata.provider_metadata(+0x40)`，再把当前 source enum append 到 `metadata.context_sources`；再次遇到同一路径时，则只继续 append source。另外，这个函数还对 `SEARCH_RESULT (=2)` 给到 2x 的 per-source budget，其余来源用常规 budget。也就是说，`context_sources/context_type/provider_metadata(empty map)` 这三个字段在 shared 层已存在直接写链。更关键的是，又补做了一次 `mapassign` 模式扫描：当前没有新的“先读 `metadata(+0x40)` 再 `runtime_mapassign*`”命中；而函数窗口里靠近 `metadata(+0x40)` 的 `runtime_mapassign_faststr` 只是把 `{cci, metadata}` pair 塞进外层 node-path 聚合 map，不是在填 `provider_metadata` 本身。因此当前更稳的说法应是：**`provider_metadata` 目前只见空 map 初始化，未见后续内容填充。**
- `shared.ReorderCCIsWithPinnedProportion` (`0x100afc0f0`) 也能更具体地解释“0.5 pinned proportion”到底按什么算：它先直接读 `metadata.is_in_pinned_scope` (`+0x48`) 把 pinned pair 抽出来，再在“pinned 子集”和“原始全量序列”之间切换；是否继续优先取 pinned，不是看 item 个数，而是看 `pinned_chars / total_chars` 是否超过目标比例。这里的 chars 不是原始源码长度，而是 `GetFormattedSnippetForType(cci, 50, formatType, true)` 返回的 snippet 长度估计，并且 emitted pair 会用 fast64 map 去重。因此这里的 `0.5` 更像**按 snippet 体量控制的混排比例**，不是“前 50% 条目来自 pinned”。
- `relevance.(*Bm25Scorer).SortCodeContextItemsByRelevance` (`0x1015035d0`) 也已把 `RetrievedCodeContextItemMetadata.scorer` 的真值钉死：`context_module.(*ContextModule).getBestScorer` (`0x10151e070`) 两个构造分支里内嵌的短串确实分别是 `tokenizer` (`0x101fb41ef`, len=9) 与 `normalized` (`0x101fca7e0`, len=10)，但真正写进 `metadata.scorer(+0x28/+0x30)` 的，是 `Bm25Scorer` (`0x101fcb9f6`, len=10)；同函数随后再把原始分数写到 `metadata.score(+0x38)`。同一窗口里仍未见对 `provider_metadata(+0x40)` 或 `is_in_pinned_scope(+0x48)` 的写入，因此当前更稳的静态解释仍是：`provider_metadata` 停留在 shared 层初始化的 empty map，而 `is_in_pinned_scope` 的真实赋值点还在更上游/别处。
- 另一个对 caller 排查很关键的纠偏：`ContextModule+0x60` 当前已能直接对应 `SetFileNotificationSink` (`0x10151be80`)；而 `language_server.setUpContextModule` (`0x1019970e0`) 又把这个槽位的真实装配链补齐了一层：它会把 `setUpContextModule.func1` (`0x101997600`) 封成 closure 写进 `+0x60`，该 closure 进一步只是在文件通知到来时转调 `workspace_manager.(*WorkspaceInfoManager).StartTrackingPath` (`0x100c89dc0`)；同时，函数里保存到 `sp+0x260` 的 `{0x101997690, ...}` 也不是“后续注册器”，而是 `runtime/trace.StartRegion(...)` 返回对象的 defer 槽位。再补一层硬证据：`notifyOfFile` (`0x10151f4f0`) 自身会先判 `ContextModule+0x60` 非空，再把 `notifyOfFile.func1` 封成 closure 丢给 `runtime_newproc`；`notifyOfFile.func1` 只是通过 sink interface 调用 `ContextModule+0x60`，遇错时也只是在 `markers.Is(...)` 不命中特定忽略哨兵时 `UploadToSentry`。再结合 `computeChangeEvents` 与 `waitForResultChans` 里都能直接看到 `PathFromURIAndFS/GetUniqueUrisFromCodeContextItems -> notifyOfFile`，当前这条链已经可以更精确地落成**本地 workspace 跟踪 / file notification sink**，不是 `RecordContextRefresh / RecordPinnedContext / RecordContextToPrompt` 的直接 RPC 发起点。
- `ApiServerClient` 侧也再收紧了一层：`NewApiServerClient` (`0x10183f200`) 明确会同时构造 `NewApiServerServiceClient` (`0x101534f40`) 与 `NewAnalyticsServiceClient` (`0x1015235e0`)，但当前可见的公开 façade 仍只稳定命中 analytics interface 的 `+0x28/+0x30/+0x40/+0x48` 这几个槽位（分别对应 `RecordCommandUsage / RecordCompletions / RecordCortexTrajectory / RecordCortexTrajectoryStep` 一类路径）。按同一类 façade 形状（`ldp [#0x88] -> ldr [slot] -> blr`）做的全二进制扫描显示，`+0x38` 只命中 `completion_provider.(*CompletionProvider).getRepository` (`0x10189c200`) 这一处 repository 接口调用，并**没有**落到 `ApiServerClient` / analytics 路径。因此仅凭 `+0x38` 槽位本身不能把 caller 认成 `RecordContextToPrompt`；当前更强的静态结论仍是：`RecordContextToPrompt` 不经由公开 `ApiServerClient` façade 发起，而是躲在别的上层对象或内部服务字段后面。
- `completion_provider.getCachableContext` (`0x101891400`) 把“completion 侧上下文缓存”也拆清了：它只被 `DocumentCacheState.RefreshCacheStateSync/Async` 调用，函数一开始先开 `Stopwatch`，在“可缓存文档切片长度 > 0”时才触发 `refreshAndFetchCcis(...)`；随后它会 `ContextModuleState.Snapshot()`，把 open documents 逐个 `Document.ToProto()`，再把 active document 包装对象通过 `DocumentPositionWrapper.ToProto()` 转成 proto，最后统一封进一个专用缓存对象（已能从 type xref 钉到 `DAT_108ad2080 = context_module_pb.ContextModuleResult`）返回。也就是说，这里缓存的是 **本地 completion 上下文 bundle（retrieved CCI + active_document proto + open_documents）**，不是 `v1internal.GenerateContentRequest.cached_content`，也不是 `ChatStartMetadata.cache_breakpoints/system_prompt_cache` 那条 prompt cache 响应链。
- `ContextModuleState.Snapshot` (`0x100af97e0`) 也把这条桥接链补成了硬证据：它在持锁状态下会直接把 state 里的 active-document bundle 从 `+0x48/+0x50/+0x58` 克隆到 snapshot 对象起始槽位，再把 open-documents slice 从 `+0x18/+0x20/+0x28` 拷到 snapshot 的 open-doc 槽位；另外还会复制 `+0x90` 的 pinned-guideline 一类字段，并在 `+0x80` 非空时做一次 `proto.Clone(...)`。这说明前面钉死的 `ActiveDocumentChangeHandler` / `CursorPositionChangeHandler` 写入，并不会停在 change-event state 里，而是会被 `Snapshot -> DocumentPositionWrapper.ToProto()` 直接消费，最终进入 completion cache 的 `ContextModuleResult.active_document`。
- 它的**实际热路径**也再收紧了一层：`getCachableContext` 自己并不经由 `ContextModule.RefreshContextForCacheWithDocument(...)` wrapper，而是直接 `bl 0x101890fd0 -> completion_provider.refreshAndFetchCcis`；后者的 Ghidra 反编译进一步显示，它又**直接**调用 `completionRefreshContextHelper(...)`，并在成功后只继续做 `Stopwatch.Lap -> ContextModule.GetRelevantCCIs -> ConstructCciWithSubrangeWithRetrievalMetadata -> ContextModuleState.Snapshot()/Document.ToProto()`。这条链上当前只见本地日志/错误包装，没有出现 `RecordContextRefreshRequest` / `RecordContextToPromptRequest` 的 `runtime_newobject`，也没有 `protojson.Marshal` / `encoding/json.Marshal` / generated connect client 调用；因此 completion cache 热路径现在更应理解为**本地上下文刷新 + CCI 裁剪 + proto 化打包**，不是上下文审计 RPC 的直接 sender。顺着同一组函数继续往后看，`RefreshContextForIdeAction` 在拿到 `BuildQueriesFromDocument` 的返回 query 条目后，也只是先回写内部 query map，再进入 `computeChangeEvents / waitForResultChans`；这组 query 条目在当前已命名主链里仍未显式流向 `RecordContextRefreshRequest.local_codebase_queries`。再补一条边界证据：`ContextModuleState.Snapshot`、`documentsToCmResult`、`stateSnapshotToCascadeContext` 当前对 `#0x88` 的定点扫描只见栈槽 `sp+0x88`，没看到新的 `state+0x88` 直接读点；换句话说，这张内部 query map 至少在现有已命名的 snapshot / 导出链里，还没有显式被搬运出去。
- 再往 helper 体内看，`completionRefreshContextHelper` 这条链的 `reason/override` 语义也被压实了：当前显式只见 `refresh_reason=1` 与 `5` 两个分支；`x10==1` 时会读取 `x11` 指向的 override bundle，只有 `x11==nil` 才回退到 `DAT_108c93fa0`，随后继续 `shared.BuildQueriesFromDocument(...)`，而 `x10==5` 则走 chat messages / model info / `GetActiveDocumentPrompts(...)` 分支，其它值直接报错。配套地，`refreshAndFetchCcis` 的 direct call 现在已能看清是 `x10=1`、`x11=PTR_DAT_108e0d718`，同时还把一个 caller-derived byte（来自 `*(arg5+0x58)+0x14`）塞进 `x7`，并固定 `x8/x9=1/1`。这说明 completion cache 主热路径本质上是**带非 nil override 的 AUTOCOMPLETE refresh**，形状上更接近 `RefreshContextForCacheWithDocument` 的内联版，而不是独立的 cache reason。
- 这一位里的 `x8` 也不再适合继续叫“未知 bool”了：`RefreshContextForIdeActionRequest` 的 getter 偏移已能直接钉出 `ide_action(+0xa0)`，而 `RefreshContextForIdeAction` 调 `computeChangeEvents(..., 0, 0, 0, request.ide_action == IDE_ACTION_SAVE, 4)`；配套 strings 里的 `IdeAction` enum 也已展开到 `UNSPECIFIED / SAVE / SELECTION_CHANGED / VISIBLE_RANGES_CHANGED / ACTIVE_EDITOR_CHANGED / STARTUP`。因此 helper 固定传入的 `x8=1`，当前更强的静态解释是**复用了 IDE_ACTION_SAVE 那一档的 position/change-check 位**，而不是新的 refresh reason 或另一颗独立业务开关。 但这里也需要纠偏：`checkPositionChange` 当前并不只写 `1/2`，它还会在 `shared.GetNodePath(...)` 比较后构造 `ContextChangeActiveNode{ active_node, document, actual_node_change }` 并写入 `9(ACTIVE_NODE)`；`computeChangeEvents` 本体还会在 `chat_messages` 非空且最后一条 payload 为 intent 时写 `3(CHAT_MESSAGE_RECEIVED)`；`checkOpenDocumentsChange` 则继续写 `4(OPEN_DOCUMENTS)`。因此更稳的表述应改成：`x8=1` 至少强制纳入 **CURSOR_POSITION** 相关变化，但整张 `ContextChangeType` set 实际是由 `computeChangeEvents + checkPositionChange + checkOpenDocumentsChange` 共同补齐的。
- 之前对 `waitForResultChans` 最后两位参数的猜测也需要纠偏：当前 raw asm 里，`waitForResultChans` 入口只稳定保存/读取 `x0/x1/x2/x8/x12`，没有读 `x9/x10/x11`；而无论 `RefreshContextForIdeAction.gowrap2` 还是 `completionRefreshContextHelper_gowrap1`，传给 `x12` 的 `closure+0x50` 都能回溯到 `runtime_makechan(..., 1)` 生成的一格 channel。换句话说，当前更强的解释是：`x12` 才是 wait/notify 侧的 channel/result sink，`x11` 在 `waitForResultChans` callee 体内并未被消费，`x7` 的业务作用仍主要停留在 helper 上游“要不要起 gowrap”的分流。 再补一层，`waitForResultChans` 开头那次 `0x100085650` 也已能对齐到 `runtime.makemap_small`；这份 map 随后会传进 `checkPositionChange` / `checkOpenDocumentsChange`。其中 `checkPositionChange` 当前可直接看到 `runtime.mapassign_fast32` / `runtime.mapaccess2_fast32`，并围绕 key `1/2/9` 做写入/查询；`checkOpenDocumentsChange` 则对同一类 map 写 key `4`。而 `waitForResultChans` 自身在 join/wrap 完错误后，还会起 `waitForResultChans.func1` 把结果送回那格 `makechan(...,1)`，并在 `ContextModule+0x60` 非空且刷新结果里确有 CCI 时走 `GetUniqueUrisFromCodeContextItems(...) -> fs.PathFromURIAndFS(...) -> notifyOfFile(...)` 对每个唯一 URI 做一次本地 file notify。因此这里更精确地应理解为**错误汇总 + 单格结果通道 + 基于 CCI URI 的 workspace tracker 通知**，而不是匿名审计 sender。
- 配套地主链 `commandPromptCacheClient.BuildPrompt` (`0x101891ad0`) 也已能收紧：它先按文档 URI 取 `DocumentCacheState`，再调 `CumulativePromptHandler.FetchCachedContextAndRefreshDecision(...)` 决定是否走一次前台 `RefreshCacheStateSync(...)`，最后把同一个 per-document handler 交给 `CumulativePromptHandler.ConstructCumulativePrompt(...)` 产出 prompt；后台 goroutine `BuildPrompt.func1` (`0x101892d40`) 只做 `RefreshCacheStateAsync(...) + pruneCache(...)`。因此这里更像**按文档维持的一份持久 cumulative/context cache handler**，而不是每次请求都新建/外发一份独立 cache request body。
- 与之配套，`ContextModule.RefreshContextForCacheWithDocument` (`0x10151cc50`) 当前可见主体只是薄薄一层 wrapper，核心仍直接落到 `completionRefreshContextHelper(...)`；因此 `CacheWithDocument` 更像“以 cache use-case 触发一次上下文模块刷新”，而不是另一份独立的外发请求体 schema。
- `context_module_pb.ContextModuleResult` 的 getter + descriptor 已把顶层布局与字段类型一起钉实：`retrieved_cci_with_subranges`（`[]CciWithSubrangeWithRetrievalMetadata`）在 `+0x08..+0x18`，`active_document`（`codeium_common_pb.Document`）在 `+0x20`，`active_document_outline`（`codeium_common_pb.DocumentOutline`）在 `+0x28`，`local_node_state`（`context_module_pb.LocalNodeState`）在 `+0x30`，`guideline`（`codeium_common_pb.Guideline`）在 `+0x38`，`open_documents`（`[]codeium_common_pb.Document`）在 `+0x40..+0x50`，`running_terminal_commands`（`[]codeium_common_pb.TerminalShellCommand`）在 `+0x58..+0x68`，`browser_state_snapshot`（`codeium_common_pb.BrowserStateSnapshot`）在 `+0x70`。再结合 `completion_provider.getCachableContext` 尾部写槽位，当前 completion cache 热路径实际只填了 `retrieved_cci_with_subranges`、`active_document` 与 `open_documents` 这三组，**没有**继续写 `active_document_outline/local_node_state/guideline/running_terminal_commands/browser_state_snapshot`。
- chat 侧结果体也补成了正反两面的硬证据：`ContextModule.GetCurrentContextModuleResultsForChatMessages` (`0x10151e290`) 末尾同样是 `runtime_newobject(&DAT_108ad2080 = context_module_pb.ContextModuleResult)`，但它当前只见写入 `+0x08/+0x10/+0x18`（`retrieved_cci_with_subranges` slice）、`+0x20`（`active_document`）以及 `+0x30`（`local_node_state`）；**没有**写 `+0x28` 的 `active_document_outline`、`+0x38` 的 `guideline`、`+0x40..+0x50` 的 `open_documents`、`+0x58..+0x68` 的 `running_terminal_commands`，也没有写 `+0x70` 的 `browser_state_snapshot`。换句话说，chat 当前结果 bundle 与 completion cache bundle 不是同一份裁剪：前者更像 **CCI + active_document + local_node_state**，后者更像 **CCI + active_document + open_documents**。
- 同一函数还补出一条很有用的边界：`GetCurrentContextModuleResultsForChatMessages` 的最后一个入参当前可直接看成**可选 active-document/doc-position override**。若该值为 `nil`，函数会 `Snapshot()` 当前 state，再从 snapshot 生成 `active_document` proto；若非 `nil`，则直接把这颗外部 wrapper `ToProto()` 后写进结果体。这说明 chat 结果里的 `active_document` 不总是“共享 state 当前值”，也可能来自调用方临时覆盖。
- 同一条链现在还多了函数类型级别的正证据：strings 里已直接出现 `GetCurrentContextModuleResultsForChatMessages` 的方法值签名 `func(context.Context, []*chat_go_proto.ChatMessage, *shared.ChatContextConfig, *doc_pos_types.DocumentPositionWrapper) (*context_module_go_proto.ContextModuleResult, error)`。因此前面那颗“带 model/source 语义的未命名对象”，现在可以直接升级成 **`*shared.ChatContextConfig`**，而不是继续泛称的 `model-bearing object`。
- 同一条链还可再收紧一层：`GetCurrentContextModuleResultsForChatMessages` 当前直接读 `ChatContextConfig(+0x58)->+0x10` 去做 allowlist/scorer 选择；而 reason=5 路径下游 `GetActiveDocumentPrompts` 明确消费的是一颗由 `GetModelInfoFromNameWithFallback(...)` 解析出来的模型对象，并在 callee 里触及 `+0x0c` 与 `+0x28` 这两处 `ModelInfo`-风格偏移。因而到目前为止，`ChatContextConfig(+0x58)` 最稳的高优先候选已经收成：**一颗 `*codeium_common_pb.ModelInfo`（或等价模型配置包装）**，而不是 `context_inclusion_type` 这类简单枚举位本身。
- 同一函数下游 `GetActiveDocumentPrompts` 本体也给了更直接的支持：它会在 `param_5` 上直接读取 `+0x0c` 与 `+0x28`，并在 `model_features` 非空时继续读一颗 `+0x0d` 的布尔位参与 prompt 分支。结合 `ModelFeatures` getter 偏移，这颗 `+0x0d` 现在已可精确落成 `RequiresLlama3Tokens`。更细一点看，这里当前先看的是 `ModelInfo.is_internal(+0x0c)`：只有 internal-model 路径才会继续取 `requires_llama3_tokens(+0x0d)`，并用其取反值去切后续 prompt 模板。也就是说，chat/prompt 主链当前消费的不是单独的模型名字符串，而是**带 feature flags 的 `ModelInfo`-类对象**；这进一步支持 `ChatContextConfig(+0x58)` 是模型配置包装而非普通枚举/字符串字段。
- `ChatContextConfig` 的作用域也能再扩一层：strings 里除了 chat refresh 那条 `func(context.Context, []*chat_go_proto.ChatMessage, *shared.ChatContextConfig, *doc_pos_types.DocumentPositionWrapper) -> *ContextModuleResult`，还直接出现了一条更靠 prompt 生成的签名：`func(context.Context, *context_module.ContextModule, *state.RequestState, *prompt_go_proto.UnifiedPromptComponents, *shared.ChatContextConfig, int, bool, bool, *memories.MemoryManager) (string, []*chat_go_proto.ChatMessagePrompt, []*codeium_common_go_proto.PromptStageLatency, []*chat_go_proto.ChatToolDefinition, *chat_go_proto.ChatToolChoice, error)`。这说明 `ChatContextConfig` 当前不是只给 `GetCurrentContextModuleResultsForChatMessages` 用的一次性参数，而是**会贯穿 context refresh 与 prompt 构造两段链路的共享配置对象**。与此同时，当前二进制里仍未露出 `ChatContextConfig` 自带 getter/方法名；因此它的字段命名现阶段仍要主要依赖消费点（如 `+0x58`、`getBestScorer(...)`、`GetActiveDocumentPrompts(...)`）反推。
- 同一条 prompt 链还能再补一层控制流正证据：`BuildPrompt.func1` 的闭包类型字符串已经把 `X4` 直接写成 `*shared.ChatContextConfig`；而闭包实装窗口里，该槽位正对应 `puVar17 + 0x468`，随后又被继续作为 `ConstructCumulativePrompt(...)` 的实参之一传下去。换句话说，**后台 refresh/build-prompt 支路不会丢掉 `ChatContextConfig`**；它会和 `UnifiedPromptComponents`、`CumulativeContextConfig`、`MemoryManager` 一起继续流到最终 prompt 物化阶段。
- 同一条 prompt 链还能再补一层真实控制流：`commandPromptCacheClient.BuildPrompt` 的反编译已明确显示，它在 `FetchCachedContextAndRefreshDecision(...)` 之后，会继续 `BuildTrajectoryFromContext(...)`，随后直接调用 `CumulativePromptHandler.ConstructCumulativePrompt(...)`。结合上面的函数类型字符串，可以把当前最稳的链路写成：**`BuildPrompt -> FetchCachedContextAndRefreshDecision -> BuildTrajectoryFromContext -> (携带 UnifiedPromptComponents + ChatContextConfig + MemoryManager 的) prompt 物化函数 -> ChatMessagePrompts`**。这说明 `ChatContextConfig` 不只是“影响上下文刷新结果”，还会实际参与最终 prompt / tool choice / latency 物化阶段。
- 同一条 prompt 链还补出了 `ChatContextConfig` 的**顶层非模型位**：`BuildPrompt` 会先直接读取 `ChatContextConfig(+0x10)`；该值为 `0` 时，传给 `FetchCachedContextAndRefreshDecision(...)` 的那颗额外 interface 输入就是 `nil`，非 `0` 时才会构造并传入非空对象。随后 `ConstructCumulativePrompt(...)` 又把同一颗 `ChatContextConfig` 原样透传给 `BuildTrajectoryFromContext(...)`；后者会直接读取 `ChatContextConfig(+0x10)` 与 `ChatContextConfig(+0x20)`，把前者作为整数上限、后者作为 `float64` 比例（为 `0` 时回退到 `0.25`）一起喂给 `getIncludableRangeForDocument(...)`。因此当前更稳的解释是：除 `+0x58` 那颗高优先候选 `*ModelInfo` 外，`ChatContextConfig` 顶层还持有一组**document-inclusion / range-selection 配置**，至少包括一颗 int cap（`+0x10`）与一颗 ratio（`+0x20`）。
- 这组顶层配置还能再收紧一层：`BuildTrajectoryFromContext(...)` 并不是无条件直接拿 `ChatContextConfig(+0x10/+0x20)` 计算当前文档范围；它会**先**调用 `GetDocumentInclusionMetadataFromTrajectory(...)` 产出一份按文档 key 索引的 inclusion metadata map，只有当前文档在这张 map 里**miss** 时，才回退到顶层 `ChatContextConfig(+0x10/+0x20)` 默认值。换句话说，`+0x10/+0x20` 现在更像**默认 inclusion cap / ratio**，而不是覆盖一切的全局强制值。
- `getIncludableRangeForDocument(...)` 本体也补出了一条更硬的语义边界：它对那颗整数 cap 先做 `cap - 0x28` 检查，低于 `0x28(=40)` 会直接返回 sentinel 错误；同时对 ratio 零值回退到 `0.25`，随后围绕当前锚点按行做向上/向下扩张。因此当前更稳的表述是：`ChatContextConfig(+0x10)` 更像**最小 40 行起的 included-line budget**，`(+0x20)` 则更像**向两侧扩张时使用的比例/偏置参数**。
- 同一条 cache 决策链还补出一条类型级纠偏：`FetchCachedContextAndRefreshDecision(...)` 那颗“可空 interface”当前与 `cortex_utils.BranchFromTrajectory(...)`、`CascadeManager.loadCommandsFromTrajectory(...)` / `updateStateForLoadedTrajectory(...)` 共享同一组 `&PTR_DAT_107a40640 + DAT_1085393c0` 包装形态。因此当前更稳的解释是：它高置信属于**trajectory-family interface/holder**，在 command prompt cache 主链里承担的是**可选 branch/derived trajectory 输入**，而不是普通布尔开关或任意匿名 selector。
- 同一条链还能再补上一条 `protoTrajectory` 级硬证据：`trajectory._ptr_protoTrajectory_.Clone` 当前会先 `proto.Clone(&PTR_DAT_107956aa0, *param_1)`，随后把返回 data 指针装进 `runtime_newobject(&DAT_1085393c0)`，并以 `(&PTR_DAT_107a40640, holder)` 形式返回。因此当前更稳的说法应再收紧为：`DAT_1085393c0` **高置信承载 `*protoTrajectory` data**，`PTR_DAT_107a40640` 则是与之配对的 trajectory 抽象接口；落到 command prompt cache 主链里，这颗可空值本质上是**可选的 protoTrajectory-backed branch/derived trajectory**。
- 这颗 branch/derived trajectory 的来源也不再抽象：`cortex_utils.BranchFromTrajectory` 当前只是 `BranchFromTrajectoryAtIndex(..., NumSteps()-1, include_all_like_bool)` 的薄 wrapper，因此 cache 主链默认拿到的是**从 source trajectory 尾步做出来的一条 branch trajectory**。同时需要纠偏的是，`BranchFromTrajectoryAtIndex` 里先前写成 `step(+0x24) == 1` 的那颗位，当前已经能直接改名为 **`CortexTrajectoryReference.reference_type(+0x24)`**：`DAT_108a83360` 现已对齐到 `cortex_pb.CortexTrajectoryReference`，其 getter 顺序也已落成 `trajectory_id(+0x08..+0x10)`、`trajectory_type(+0x18)`、`step_index(+0x1c)`、`step_type(+0x20)`、`reference_type(+0x24)`；而 raw enum strings 也已把它收成 **`UNSPECIFIED(0) / PRUNE(1) / FORK(2)`**。因此这里更稳的表述应改成：函数会先校验 index，再从目标 step 开始逆向扫描 source trajectory；必要时按**伴随 reference 的 `reference_type == PRUNE(1)`** 做筛选，随后为新 branch 生成 fresh UUID 并回填 trajectory / reference 字段。换句话说，`SetTrajectoryStartIndexForCachedContext(...)` 看到的并不是一颗抽象“selector”，而是**已经实体化的一条 branched protoTrajectory**；`trajectory_start_index(+0x28)` 只是后续围绕这条 branch 计算出来的裁剪起点。
- `trajectory_start_index(+0x28)` 的消费侧也已经不是猜测：`TrajectoryToChatMessagesToTokenLimitOrStepIndex(...)` 入口先做 `NumSteps() <= start_index` 的越界检查，随后从尾步开始倒着扫 branch trajectory；只有 `current_step_index >= start_index` 时，才继续 `shouldIgnoreStepForConversion(...)`、`shouldIgnoreEphemeralMessageStep(...)` 与 `StepToChatMessages(...)`。因此这颗位当前更精确的语义应写成：**branch trajectory 在转成 chat message prompts 前的“硬裁剪下界”**，不是软性的优先级或排序提示。
- 同一条 converter 链还能再补一层过滤细节：`gemini_coder.Step` 当前 getter 已可直接落成 `type(+0x08)`、`status(+0x0c)`、`step oneof pair(+0x30/+0x38)`；raw enum strings 也已把两颗 magic number 对上：**`type=0x17 -> CORTEX_STEP_TYPE_VIEW_FILE_OUTLINE`**，**`status=3 -> CORTEX_STEP_STATUS_PENDING`**。因此 `shouldIgnoreStepForConversion(...)` 现在至少能稳定解释成：**忽略 nil step、忽略非 pending 的 view-file-outline step、忽略 `checkpoint.intent_only(+0x0c)=true` 的 checkpoint step**，其后才继续看 `isInvalidRenderOldestStep(...)`。与此同时，`shouldIgnoreEphemeralMessageStep(...)` 只对 `step.GetEphemeralMessage()` 生效，并在 `CortexStepEphemeralMessage.content(+0x08..+0x10)` 与 `media(+0x18..)` 同时为空时直接忽略；而 `stepIsStableForConversion(...)` 已能继续收成**单值状态白名单**：`cortex_utils.init` 当前只往 `DAT_108ebb510/518` 写入一颗状态 `3 = PENDING`，除此之外仅对 **`run_command.command_id(+0x60..)` 非空** 的 step 做额外保留。再往下一层，`isInvalidRenderOldestStep(...)` 当前也已钉实：它先对 `Step.WhichStep()` 查 `DAT_108eb4f60`，而 `chatconverters.init` 已把这张 kind-map 的 3 个命中值展开成 **checkpoint (`0x1e`) / conversation_history (`0x6f`) / knowledge_artifacts (`0x70`)**；只有 oldest-step 命中这 3 类时，才继续检查 **`status != PENDING`**，未命中时直接视为“非 invalid render oldest step”。新的 xref/decompile 还进一步纠正了第二张表的语义：`DAT_108eb4f68 = { ephemeral_message (0x67), system_message (0x72) }` 当前在窗口里只见 `chatconverters.init` 自身读写；运行时真正的 chat-judge dispatch 发生在 `TrajectoryChatJudgeConverter.StepToJudgeString`，它会对 converter 自身持有的 map 做 `runtime_mapaccess2_fast32(&DAT_108227ee0, self+0x08, step.type(+0x08))`，命中时直接调专用 converter，未命中再回退通用 `TrajectoryChatConverter.StepToJudgeString`。也就是说，`trajectory_start_index` 之外，这条 prompt 裁剪/转换链本身还叠了一层**按 step type/status/payload 的过滤器与 converter dispatch**，且其中“stable 状态”当前其实只剩 **`PENDING`** 一档。
- prompt 侧还有另一张独立的 **string allow-map**：`prompt.init` 当前会调用 `prompt_prompt_map_init_0()`（`0x1013eae50`）去填 `DAT_108237660`。这条初始化链在现有反编译里已可直接看到：它会遍历一组字符串切片，对每行先 `strings.TrimSpace(...)`，再跳过空行与 `#` 注释行，最后执行 `runtime_mapassign_faststr(...)=1`。更重要的是，当前已经能把这张 allow-list 的实际条目收出来：**`CORTEX_STEP_TYPE_CODE_ACTION`、`GIT_COMMIT`、`GREP_SEARCH`、`VIEW_FILE`、`RUN_COMMAND`、`FIND`、`COMMAND_STATUS`、`CLIPBOARD`、`VIEW_FILE_OUTLINE`**。因此 `shouldFilterTrajectoryStep(...)` 对非特殊 step 分支当前不是“拍脑袋 hardcode”，而是**拿 `CortexStepType.String(step.type)` 去查一张由 prompt.init 预装好的 9 项字符串 allow-list**；未命中这张 allow-map 的 step type 会被直接过滤。
- 同一批初始化里还有一组紧邻 `DAT_108eb4f68` 的 **no-op string converter 安装表**：`chatconverters.init` 会把 10 个 `NewNoOpStringConverterFn` 绑定到 `WhichStep()` 值 `0x0c/0x14/0x24/0x31/0x32/0x34/0x5d/0x5e/0x66/0x74`。这些值当前已能对齐成具体 step-kind：**finish / planner_response / suggested_responses / tool_call_proposal / tool_call_choice / trajectory_choice / task_boundary / notify_user / knowledge_generation / agency_tool_call**。同时，`ephemeral_message / system_message / conversation_history / knowledge_artifacts` 这 4 类 step 当前也已经看到独立 converter 家族：`NewEphemeralMessageStringConverter`、`NewSystemMessageStringConverter`、`NewConversationHistoryStringConverter`、`NewKnowledgeArtifactsStringConverter`。其中 `SystemMessageStringConverter.ToOutputString` 会把消息正文包进 XML tag，`ConversationHistory / KnowledgeArtifacts` 直接回传 payload string，而 `EphemeralMessageStringConverter.ToOutputString` 则在 inline content 之外，还会对一颗 path-like 字段尝试 `os.ReadFile(...)` 并拼接文件内容。因此这里当前更稳的结论应是：converter 链除了“过滤掉某些 step”，还会对一批特定 step-kind **保留结构但输出空字符串**，并对另一批 step-kind **走专用的字符串格式化器**。
- `shouldFilterTrajectoryStep(...)` 的特殊分支也可继续收紧：除了前面已经确认的 `step.status` 白名单与 `run_command.command_id` 兜底外，它还会在 `step.GetViewFile()` 非空时，直接读取 `CortexStepViewFile.absolute_path_uri(+0x08..+0x10)`、`start_line(+0x18)`、`end_line(+0x1c)`，再与调用方传入的 `path -> [start,end]` 区间 map 做 overlap 判断。也就是说，这条 special 分支当前不是“任意 special step 放行”，而是**要求 `view_file` 的路径命中且行段与目标区间有交集** 才放行。
- 这条 special 分支里那颗之前未命名的 metadata 位，也已经落成真实字段：`step.metadata(+0xf8)` 现已可直接对齐到 **`CortexStepMetadata.cortex_request_source`**。相邻后段 getter 也已补齐为 `tool_call_output_tokens(+0xfc)`、`source_trajectory_step_info(+0x100)`、`snapshot_metadata(+0x108)`、`internal_metadata(+0x110)`、`wait_for_previous_tools(+0x118)`。更重要的是，`CortexRequestSource` 的 descriptor hex 已把当前可见值顺序钉实为 **`UNSPECIFIED=0`、`CASCADE=1`、`USER_IMPLICIT=2`**。因此 `shouldFilterTrajectoryStep(...)` 当前那条 special 分支现在应直接表述为：**`cortex_request_source == CORTEX_REQUEST_SOURCE_CASCADE(1)`**，而不是匿名 bit，也不是先前宽猜的 `USER_IMPLICIT`。
- 同时需要和另一颗“source”字段明确拆开：当前多条常见 step constructor 已能稳定看到 **`CortexStepMetadata.source(+0x38)`** 的写值——`createErrorStepMetadata -> 5`、`documentToStep / userInputStepFromRequest / codeActionIntentToStep -> 4`、`injectUserMessageStep / injectToolCallStep -> 6`。而继续往 tool/hook 侧补查后，`createUserResponseStep` 与 `PreToolHookConverter.ToolCallToCortexStep` 当前也仍未显式把 `cortex_request_source(+0xf8)` 写成非零。因此这里当前更稳的拆分应是：**step-level source(+0x38)** 与 **request-level source(+0xf8)** 是两颗不同字段；`shouldFilterTrajectoryStep(...)` 特殊分支盯的是后者，不是前者。
- 还补了一条自动化负证据：对所有引用 `DAT_108c26aa0` 的已命名函数做统一筛选后，当前**没有**发现“同一 `CortexStepMetadata` 对象在 constructor 内被直接写 `+0xf8`”的窗口。也就是说，`request-level source(+0xf8)` 目前更像后续 patch-up/merge 结果，而不是常见 step constructor 的原位初始化字段。
- 终于把这条 patch-up 链的**正向写点**补出来了：`cortex_implicit.(*UserImplicitTrajectoryWrapper).AddOrUpdateCascadeStep` 会先读 `step.metadata.source(+0x38)`，若命中 `USER_EXPLICIT(4)` 且 `step.type != 0xe` 则直接返回；否则对同一颗 metadata 指针执行 **`*(step.metadata + 0xf8) = 1`**。结合上面已经钉实的 `CortexRequestSource` 数值表，这里就是把 `CortexStepMetadata.cortex_request_source` **后置补写成 `CASCADE(1)`**。因此这条链现在可以明确写成：**constructor 不写 `+0xf8`，但 cascade trajectory wrapper 在 `AddOrUpdateCascadeStep` 上会对既有 step metadata 打 `CASCADE` 标签。**
- 就 `step-level source(+0x38)` 本身而言，也不再需要只停在“谨慎归因”：`CortexStepSource` 的 descriptor hex 已把当前可见值顺序钉实为 **`UNSPECIFIED=0`、`MODEL=2`、`USER_IMPLICIT=3`、`USER_EXPLICIT=4`、`SYSTEM=5`、`SYSTEM_SDK=6`**。因此现有构造点可以直接落成：`source=6 -> SYSTEM_SDK`，`source=5 -> SYSTEM`，`source=4 -> USER_EXPLICIT`。又补了两条 `SYSTEM(5)` 的正向写点：`mixins.GetConversationalHooks.NewMessageDeliveryHook.func3` 与 `language_server.(*Server).CopyTrajectory` 当前也都可直接看到 `runtime_newobject(&DAT_108c26aa0)` 后执行 **`*(metadata + 0x38) = 5`**。顺带一提，`TrajectoryChatJudgeConverter.StepToJudgeString` 开头那张黑名单当前也已钉成**单值表 `[5]`**，也就是它只会对 **`step.metadata.source == SYSTEM(5)`** 做日志后直接返回空输出。
- 同一条 `step-level source(+0x38)` 写链又补出一条新的正向证据：`gemini_coder_framework_generator.(*InjectedPlannerGenerator).Generate` 当前可直接看到 `runtime_newobject(&DAT_108c26aa0)` 后执行 **`*(metadata + 0x38) = 2`**，也就是明确写入 **`CORTEX_STEP_SOURCE_MODEL(2)`**。因此 `MODEL(2)` 不再只是 descriptor 枚举项，而已能落到具体生成器业务链。
- 与此同时，`AddOrUpdateCascadeStep` 里那颗 `step.type != 0xe` 现在也更适合保守表述：重新对 `CortexStepType` descriptor hex 定点后，当前可见公开枚举值从 `VIEW_CODE_ITEM(0xd)` 直接跳到 `ERROR_MESSAGE(0x11)`，并没有露出 `0xe` 对应的名字。因此这里当前不要把 `0xe` 草率映成某个已知 step-type；更稳的说法是：它是一颗**当前未在公开 `CortexStepType` descriptor 中露名的内部/遗留 type 值**。
- 还补了一条负证据：按汇编窗口重新扫过所有 `CortexStepMetadata` 相关 `source(+0x38)` 写点后，当前已能明确落常量的只有 `2/4/5/6`，也就是 `MODEL / USER_EXPLICIT / SYSTEM / SYSTEM_SDK`；**没有**看到把 `3 = USER_IMPLICIT` 直接写进 `source(+0x38)` 的同级别窗口。因此 `USER_IMPLICIT(3)` 这颗 source 当前仍未拿到直写闭环，更像参数透传或另一条未命名 helper 链的结果。
- 还排掉了 `createUserResponseStep` 这个先前看起来像“复制 `source(+0x38)`”的候选：它读取的那颗上游 oneof 当前已可直接对齐到 `Step.GetBrowserSubagent()`，而 `CortexStepBrowserSubagent` 的 getter 也已显示 `media(+0x38..+0x48)`、`result(+0x50..+0x58)`、`task_name(+0x60..+0x68)`、`task_summary(+0x70..+0x78)` 等布局。因此 `createUserResponseStep` 里那段 `+0x38/+0x40/+0x48` 读取更稳地应理解为**复制 `BrowserSubagent.media` 三元组**，不是 `CortexStepMetadata.source` 的透传写链。这进一步说明 `USER_IMPLICIT(3)` 目前仍未在高优先候选里露出正向来源。
- 还补了一条汇编级纠偏：在 `documentToStep`、`cciToStep`、`codeActionIntentToStep`、`userInputStepFromRequest` 等窗口里，`source(+0x38)=4` 的附近经常会跟着一个 `#3` 常量；但这颗 `3` 当前对应的是外层 **`Step.status = PENDING(3)`**，不是 `CortexStepMetadata.source = USER_IMPLICIT(3)`。因此后续再看类似窗口时，不能把“紧邻出现了 3”误当成 `USER_IMPLICIT` 的证据。
- 还把 `PreToolHookConverter` 这条剩余间接候选收紧了一层：它那次 `config.MergeConfigs(..., metadata)` 的类型参数当前已经能通过指针链对齐到 `CortexStepMetadata` 本体，而不是另一颗无关配置对象。也就是说，`PreToolHookConverter.ToolCallToCortexStep` 当前虽然仍未露出 `source(+0x38)=3` 的直接写点，但它确实在做一次**typed `CortexStepMetadata` merge**。因此如果后续 `USER_IMPLICIT(3)` 要从“参数透传/对象拷贝”路径里出来，这条链依然是少数值得继续保留的高优先候选。
- 又把这次 typed merge 的**实际 merge 语义**也收紧了：`cortex_config.MergeConfigs_go.shape.ptr_uint8_` 当前本体就是标准的 `proto.Clone(base)` / `proto.Merge(clone, override)` 骨架；若 base 为空则直接 clone override，否则先 clone base，再把 override merge 进 clone。也就是说，`PreToolHookConverter.ToolCallToCortexStep` 这里若后续真出现 `source = USER_IMPLICIT(3)`，当前更像是**上游 metadata override 已带该值并经 proto.Merge 继承下来**，而不是在本函数里做了一次直接常量写。
- 还补了一条控制流侧边界：`PreToolHookConverter.ToolCallToCortexStep` 只有在 `applyPreToolHooks()` 返回后的 **hook-result flag byte (`+0x5f`) 置位** 时，才会真的去 new 那颗 `CortexStepMetadata` override 并执行 typed `MergeConfigs`。因此这条链当前不应被理解成“所有 tool-call step 的默认 metadata 赋值路径”，而更像**pre-tool hook 命中后的条件性 metadata 继承路径**。
- 还把 pre-hook MCP 包装层的语义纠正清楚了：`CustomizationMixinWrapper.PreInvocationHooks.NewCustomPreHooksMcpHook.func1` 当前实际调用的是 **`callMCPTool<InjectSteps []injectedStep>`**，命中后继续走 `injectSteps(...)`；不是一颗在窗口里直接暴露 `allow_tool / deny_reason / overwrite` 的简单决策结构。因此沿 pre-hook 线去追 `USER_IMPLICIT(3)` 时，当前更应该盯的是**步骤注入后携带的 metadata/base**，而不是先假定存在一颗裸露的 overwrite map 在直接写 `source`。
- 还把 `injectSteps(...)` 的能力边界补清楚了：它当前只稳定支持 injected-step kind **`tool_call`** 与 **`user_message`**，分别要求元素 `slot[2]` / `slot[3]` 非空后继续走 `injectToolCallStep(...)` / `injectUserMessageStep(...)`。若 kind 不是这两类，则直接报 “unrecognized command”。更重要的是，这个窗口里当前**没有**露出任何显式的 metadata/source 覆写字段；因此 pre-hook MCP 路径目前仍应主要理解为**步骤注入**，而不是一条已经静态暴露 metadata source overwrite 的路径。
- 把上面的分发规则与已知 source 写点合起来看，这条注入链还能再收紧一步：`injectToolCallStep` 与 `injectUserMessageStep` 当前都稳定写 `CORTEX_STEP_SOURCE_SYSTEM_SDK(6)`。因此 **`injectSteps` 路径本身只能稳定产出 `SYSTEM_SDK(6)` step**，它现在已经不能解释 `USER_IMPLICIT(3)`；pre-hook 线若还要闭环到 `USER_IMPLICIT`，当前只剩 typed `CortexStepMetadata` merge 那条间接继承链值得继续追。
- 还把 `applyPreToolHooks()` 的返回对象类型钉到了 `ChatToolCall`：尾段当前会 `proto.Clone(&PTR_DAT_10795d700, ...)`，而 `PTR_DAT_10795d700` 已可通过 `_ptr_ChatToolCall_.ProtoReflect` 对齐到 `codeium_common_pb.ChatToolCall`。clone 之后，它只稳定改写 `+0x28/+0x30`，也就是 **`ChatToolCall.arguments_json`**。因此这条 pre-hook allow-tool 路径当前最直接的效果，是**把 overwrite map 累积并 marshal 成 JSON，然后在有变化时覆盖 tool-call 的 `arguments_json`**；这进一步说明它不是一条在本地直接写 `metadata.source` 的链。
- 把 callsite 与 callee 合起来看，`applyPreToolHooks()` 的返回形态也能继续收紧成：**`(modified_tool_call *ChatToolCall, changed bool, err error)`**。当前只有在 overwrite map 真正导致 `arguments_json` 变化时，它才 clone 一份 `ChatToolCall` 并把 `changed` 置位；否则就直接走“无变化”的返回路径。也就是说，`ToolCallToCortexStep` 这里拿到的不是泛化“hook patch 对象”，而是**一颗可选的改写后 `modified_tool_call`**。这也解释了为什么后续 typed `CortexStepMetadata` merge 只稳定写 `+0x48 = modified_tool_call`。
- 又把 pre-hook merge 实际改的字段补成了 getter 级硬证据：`CortexStepMetadata.GetToolCall = +0x40`、`GetModifiedToolCall = +0x48`、`GetArgumentsOrder = +0x50..+0x68`。而 `PreToolHookConverter.ToolCallToCortexStep` 在进入 typed `MergeConfigs(CortexStepMetadata, base, override)` 前，当前只稳定对新建 override metadata 写 **`+0x48 = modified_tool_call`**。因此这条 pre-hook 线当前更准确的静态解释是：**把“改过 arguments_json 的 ChatToolCall”挂到 `metadata.modified_tool_call` 上，再 merge 进结果 step**；它进一步不像 `USER_IMPLICIT(3)` 的直接来源。
- 又补了一条广域负证据：继续按相关包做 source 消费扫描后，当前除了前面已经钉住的 `AddOrUpdateCascadeStep` 与 `TrajectoryChatJudgeConverter.StepToJudgeString` 这类直接窗口外，**没有**再看到新的业务级 `source(+0x38)` 比较点。这进一步支持当前对 `CortexStepSource` 的更稳表述：它在这个二进制里主要还是**provenance/记录标签**，而不是被普遍拿来做运行时分流的硬开关；`USER_IMPLICIT(3)` 也因此更应继续视作“枚举存在、活跃写点未见”的保守缺口。
- `local_node_state` 本身也能再收紧一层：`context_module_pb.LocalNodeState.GetCurrentNode` 在 `+0x08`，`GetClosestAboveNode` 在 `+0x10`，`GetClosestBelowNode` 在 `+0x18`。因此 chat 结果里出现的 `local_node_state` 更像**当前文档 AST/语法节点邻域**，而不是浏览器页面或终端命令快照；这也与同一函数窗口里未写 `browser_state_snapshot` / `running_terminal_commands` 的负证据相互印证。
- `local_node_state` 的生成链也闭得更实了：`ActiveNodeChangeHandler.updateActivityHistory` (`0x101517e90`) 一开始就 `runtime_newobject(&DAT_1089c41a0)` 直接 new `LocalNodeState`，随后对 active-node payload 的 `document` 调 `document.UntrustedDocumentAndPositionFromProto(...)`，再经 `CodeContextItemIndex.RetrieveCodeContextItemsForInUseDocumentConfig(...)` 取当前 in-use document config 下的节点/CCI 视图。接着它会对 `ActivityHistoryIndex` 显式 `Prune(3600000000000)`，也就是**只保留 1 小时窗口**，然后把 file URI 与 node path 继续写回 activity history。最后遍历节点集合，按当前位置与 node span 的相对关系填 `current_node / closest_above_node / closest_below_node`，并把整份 `LocalNodeState` 挂回共享 state 的 `+0x80`。因此 chat `ContextModuleResult.local_node_state` 现在不宜再写成“推测 AST 邻域”，而应视为**由 ActiveNode change 驱动、带 1 小时活动历史剪枝的真实节点邻域状态**。
- 又补出**第三条** `ContextModuleResult` 构造链：`language_server.documentsToCmResult` (`0x10197db60`) 会直接 `runtime_newobject(&DAT_108ad2080)`，先把 `DocumentPositionWrapper.ToProto()` 写到 `active_document(+0x20)`，再把 `Document.ToProto()` 列表塞到 `open_documents(+0x40..+0x50)`；随后它不是走动态终端流，而是逐条调用 `terminal.(*StaticTerminalShellCommand).ToProto` (`0x100d201d0`) 填 `running_terminal_commands(+0x58..+0x68)`；最后若 `browser_state.GetIfRecentlyActive(...)` 为真，则 `BrowserState.TakeSnapshot -> BrowserStateSnapshot.ToProto`，把结果写到 `browser_state_snapshot(+0x70)`。这条链当前由 `language_server.generateInputStep` 调起，因此更像**prompt/input step 组装用的文档/终端/浏览器环境快照**，而不是 completion cache 热路径，也不是 `GetCurrentContextModuleResultsForChatMessages` 那条 chat CCI/AST 主链。
- 这条“环境快照”链现在还能再压到 getter 面：`codeium_common_pb.BrowserStateSnapshot` 当前稳定可见 `timestamp`、`user_active_page_id`、`pages` 三个 getter；其页面项 `browser_pb.SerializablePageState` 又暴露 `page_id`、`metadata`、`dom_tree`、`screenshot`、`agent_mouse_position`、`console_logs`、`added_time`、`serialized_dom_tree`、`media_screenshot`。同时，`terminal.(*StaticTerminalShellCommand)` 的 getter 面至少有 `id`、`command_line`、`cwd`、`shell_pid`、`source`、`start_time`、`end_time`、`last_updated_time`、`exit_code`、`status`、`output`。因此这里的 `browser_state_snapshot` / `running_terminal_commands` 更应理解为**浏览器页面状态 + 终端命令快照**；其中 `agent_mouse_position` 也属于浏览器页面状态的一部分，不是宿主机鼠标/HID 采集，更不是 completion cache 热路径会默认带上的字段。再沿写入链往上看，`agent_mouse_position` 目前命中的 setter 是 `browser_state.PageState.SetAgentMousePosition` (`0x1012d77b0`)，其上游仍落在 `BrowserPage.MoveMouse` (`0x1012ce570`) / `browser.(*Operator).MoveMouse` (`0x1013a8880`) 这条 Playwright/CDP 浏览器控制链；随后才由 `BrowserStateSnapshot.ToProto` (`0x1012de830`) 落进 `SerializablePageState.agent_mouse_position`。因此它应理解为**browser-state 快照字段**，不是 completion cache，也不是宿主机 HID 采集。
- 又把 `documentsToCmResult` 到 prompt 层之间的边界收紧了一层：`prompt_pb.UnifiedPromptComponents` 的 getter 当前只落在 `context_module_result(+0x08)`、`cortex_trajectory(+0x10)`、`command_intent_info(+0x18)`、`chat_messages(+0x20..+0x38)`、`code_diagnostics(+0x38..+0x50)`、`knowledge_base_groups(+0x50..+0x68)`；`analytics_pb.RecordPromptRequest` 也只是把 `unified_prompt_components` 挂在 `+0x80`。但 `language_server.generateInputStep` 里真正 `runtime_newobject` 的 `DAT_108b31b60` 会被一路写到 `+0xd0`，而且相同 type addr 还复用在 `injectUserMessageStep`、`userInputStepFromRequest`、`createUserResponseStep`、`codeActionIntentToStep`、`KnowledgeGenerationSubagentHandler.Handle`。因此当前更强的静态解释是：`documentsToCmResult` 先挂到一类 step 运行时对象（在 `generateInputStep` 窗口里可见写到该对象 `+0x38`），后续再被上层 prompt 逻辑折进 `UnifiedPromptComponents.context_module_result`，而不是在这里直接 new 出 `UnifiedPromptComponents` 或 `RecordPromptRequest`。
- 与之配套，command 路径里的 `command_prompt_components` 也被压实了：`ShrinkPromptComponentsForTelemetry` (`0x1013edd70`) 当前只有两处业务 xref——`ApiServerClientV2.RecordCommandUsage` 与 `ApiServerClient.RecordCommandUsage`。两处 callsite 当前都直接传同一组 shrink 常量：`400`、`20000`、`0.5`。函数会 clone 一份 `UnifiedPromptComponents`，然后**不是**整块丢弃上下文，而是定点收缩：对 `command_intent_info.input_document(+0x28)` 做 `shrinkDocProto(...)` 并同步修正 `selection_start_line/+0x30`、`selection_end_line/+0x38`；对 `context_module_result.active_document(+0x20)` 同样做 `shrinkDocProto(...)`，并对 `active_document_outline(+0x28)` 做 `shrinkDocumentOutline(...)`；此外还会把 `retrieved_cci_with_subranges(+0x08..+0x18)` 按调用方 limit 截断，并继续下钻若干 nested map 清空内部某个 `+0x18` 字符串槽位。也就是说，**`command_prompt_components` 本质上是 `UnifiedPromptComponents` 的 telemetry-redacted clone**，而不是另一套独立 prompt schema。
- `shrinkDocumentOutline(...)` 自身也给了更细的 shape：它先调用 `removeDocumentLineElementsFromDocumentOutline()` 去掉 line-level 元素；随后对 outline 节点里带 `CodeContextItem` 的项，按 `context_type(+0x78)` 做进一步裁剪——当前可直接看到 `context_type in {1,2}` 与 `context_type == 4` 会分别删除两类不同的 snippet-map key，并把节点内部若干 nested map value 的 `+0x18` 字符串槽位清空。结合现有 `CodeContextType` 枚举，这里更像是在对 **FUNCTION / CLASS / NAIVE_LINECHUNK** 这几类节点做更激进的 outline 摘要化，而不是简单丢弃整棵 outline。
- 反过来，`RecordContextToPrompt` 这条独立审计 RPC 当前又多了一层**分离证据**：无论是 analytics 侧 generated client wrapper `analyticsServiceClient.RecordContextToPrompt` (`0x101524240`)，还是 api-server 侧 wrapper `apiServerServiceClient.RecordContextToPrompt` (`0x101540d10`)，当前 xref 仍都只剩自跳和 data metadata；`RecordContextToPromptRequest.Reset` (`0x1009036b0`) 也仍只见自身尾跳/data ref。再加上 `ShrinkPromptComponentsForTelemetry` 本体里当前完全**没有** `RecordContextToPrompt` 相关引用，这更支持：**`command_prompt_components` 与 `RecordContextToPrompt` 是两条分离链，前者是 command telemetry 的裁剪副本，后者的 client-side builder 仍未在当前二进制里显式暴露。** 另一条同方向旁证也一致：analytics 侧的 `BatchRecordPrompts` / `RecordPromptRequest` 目前也仍只出现在 generated request/response、service handler 与 connect client 层，没看到新的命名业务 façade；其中 `RecordPromptRequest` 的 request type 当前直接是 **零 xref**，`BatchRecordPromptsRequest` 的 request type 也只命中 analytics/api-server 两个服务端 handler 的 decode `newobject`。因此 prompt analytics 这组 RPC 当前同样不宜直接当成“已在业务层显式发起”的链路。
- 这也顺手纠正了先前的简写：`ContextModuleResult` 顶层并没有独立的 `active_position` 字段。`getCachableContext` 里虽然可见 `DocumentPositionWrapper.ToProto()`，但它最终只可能落到 `active_document` 槽位或中间值；因此更精确的说法应是“**CCI + active_document proto + open_documents**”，而不是“CCI + open docs + 单独 active position 字段”。
- `ContextModule.GetRelevantCCIs` (`0x10151abf0`) 也可从 `is_in_pinned_scope` / `RecordContext*` 候选里继续排除：它当前只被 `completion_provider.refreshAndFetchCcis` 调用，主链是 `ContextToAutocompletePrompt -> GetAbsolutePath/Uri overlap` 这套 completion 相关裁剪逻辑，未见 `RetrievedCodeContextItemMetadata` 构造，也未见 `is_in_pinned_scope(+0x48)` 的读写。因此 completion cache 的“取相关 CCI”路径不宜再和 chat context telemetry / pinned_scope 写点混在一起。
- 又补了一条**不要把不同 cache 混写**的正证据：BYOM `GetStreamingExternalChatCompletions.func1.4` 在调 `getStreamingTextCompletion` 前，会直接做 `Cache.Get(self+0x18, &PTR_PTR_1079e5ac0, ...)`；结合前文缓存表，`self+0x18` 正是 `fetchUserInfo` cache。随后取回的字符串对只被装进 helper `+0x20/+0x28`，作为 BYOM 请求侧的旁路用户信息输入；它不属于 `DocumentCacheState/getCachableContext` 这条 completion context cache，也不是 prompt cache / `ChatStartMetadata` 那条链。


- **上下文模块默认装配表**也从缓存文档侧补齐了：`language_server.setUpContextModule` (`0x1019970e0`) 会先在栈上直接构造 `map[ContextChangeType][]CodeContextItemProviderInterface`，当前静态可见的默认分配只有三项：`1(ACTIVE_DOCUMENT) -> [ImportCodeContextItemProvider, LocalDirectoryCodeContextItemProvider]`、`4(OPEN_DOCUMENTS) -> [OpenDocumentCodeContextItemProvider]`、`2(CURSOR_POSITION) -> [LastActiveDocumentContextItemProvider]`。随后这张 map 被传给 `NewContextModuleFromWorkspace(...) -> NewContextModule(...)`，再注入对应 handler。换句话说，completion/chat 共用的 context-module 默认 source 组合，并不是运行时随意拼出来的，而是有一张固定的 `change type -> provider slice` 装配表。进一步看 `NewContextModule` 本体，当前 handlerMap 也只稳定注册 `1/4/2/3/[9]`，未见 `6(PINNED_CONTEXT)` / `7(PINNED_GUIDELINE)`；配套地，`ContextChangePinnedContext` / `ContextChangePinnedGuideline` 及其 payload getter 目前也都只有 data refs、没有业务 caller。因此 schema 里的 pinned 相关对象，当前不要直接等同于“已经进入默认上下文刷新主链”。
- `NewContextModuleFromWorkspace` (`0x10151b250`) 还补出了一条**workspace 级上下文状态读盘尝试**：它会先调用 `NewContextModule(...)` 建 fresh module，成功后再在 workspace 路径下拼接固定文件名 **`context_state`**，随后走 `fs.Path.Stat` + 读取 + **`proto.Unmarshal(data, *context_module_pb.PersistentContextModuleState)`** 尝试恢复持久化状态；这里的对象类型不再只是猜测，`runtime_newobject(&DAT_1088ea860)` 现已能通过 `(*PersistentContextModuleState).Reset` 的地址引用直接对齐。配套 getter 也至少钉出两个持久字段：`pinned_guideline(+0x08, field 1)` 与 `pinned_context_scope(+0x10, field 2)`。路径解析 / `Stat` / 反序列化失败都只会 `UploadToSentryContext(...)` 后继续返回。更关键的是，当前 ARM64 成功分支也显示：`proto.Unmarshal` 成功后，`NewContextModuleFromWorkspace` 会**直接返回新建好的 module**，没有继续显式读取或 apply 这份 `PersistentContextModuleState`；配套 getter `GetPinnedGuideline` / `GetPinnedContextScope` 目前也都只剩 data refs、没有业务侧 caller。进一步往保存侧追，`proto_saver.DiskSaver[go.shape.*uint8].Save` (`0x10199d780`) 的 direct caller 当前只剩 `language_server.(*Server).CreateReplayWorkspace` 与四个 `DiskSaver[*ImplicitTrajectory/*Trajectory].Save` wrapper；同包已命名的 `DiskSaver` 泛型实例也只稳定出现 `ImplicitTrajectory` / `Trajectory` 两类，没有 `PersistentContextModuleState` 对应的 `Save/Load/ListIDs/Prune`。而 `CreateReplayWorkspace` 窗口里还能直接看到 `ReadTrajectoryFromBigQuery -> BranchFromTrajectoryAtIndex -> replayDownloadPath -> DiskSaver.Save`，明显属于 replay/trajectory 导出链，不是 workspace `context_state` 落盘。因此这里虽然存在一份**独立于 prompt cache 的 workspace-local context state**，不要和 `PromptCacheOptions` 或 `DocumentCacheState` 混写；但以现阶段静态证据看，它仍是**只见 read/Unmarshal、不见 write/Marshal** 的持久文件入口，更像未接通或遗留的恢复尝试，而不是已确认会在该主路径里生效的恢复状态。
- `NewContextModuleFromWorkspace` (`0x10151b250`) 还补出了一条**workspace 级上下文状态读盘尝试**：它会先调用 `NewContextModule(...)` 建 fresh module，成功后再在 workspace 路径下拼接固定文件名 **`context_state`**，随后走 `fs.Path.Stat` + 读取 + **`proto.Unmarshal(data, *context_module_pb.PersistentContextModuleState)`** 尝试恢复持久化状态；这里的对象类型不再只是猜测，`runtime_newobject(&DAT_1088ea860)` 现已能通过 `(*PersistentContextModuleState).Reset` 的地址引用直接对齐。配套 getter 也至少钉出两个持久字段：`pinned_guideline(+0x08, field 1)` 与 `pinned_context_scope(+0x10, field 2)`。路径解析 / `Stat` / 反序列化失败都只会 `UploadToSentryContext(...)` 后继续返回。更关键的是，当前 ARM64 成功分支也显示：`proto.Unmarshal` 成功后，`NewContextModuleFromWorkspace` 会**直接返回新建好的 module**，没有继续显式读取或 apply 这份 `PersistentContextModuleState`；配套 getter `GetPinnedGuideline` / `GetPinnedContextScope` 目前也都只剩 data refs、没有业务侧 caller。进一步往保存侧追，`proto_saver.DiskSaver[go.shape.*uint8].Save` (`0x10199d780`) 的 direct caller 当前只剩 `language_server.(*Server).CreateReplayWorkspace` 与四个 `DiskSaver[*ImplicitTrajectory/*Trajectory].Save` wrapper；同包已命名的 `DiskSaver` 泛型实例也只稳定出现 `ImplicitTrajectory` / `Trajectory` 两类，没有 `PersistentContextModuleState` 对应的 `Save/Load/ListIDs/Prune`。而 `CreateReplayWorkspace` 窗口里还能直接看到 `ReadTrajectoryFromBigQuery -> BranchFromTrajectoryAtIndex -> replayDownloadPath -> DiskSaver.Save`，明显属于 replay/trajectory 导出链，不是 workspace `context_state` 落盘。因此这里虽然存在一份**独立于 prompt cache 的 workspace-local context state**，不要和 `PromptCacheOptions` 或 `DocumentCacheState` 混写；但以现阶段静态证据看，它仍是**只见 read/Unmarshal、不见 write/Marshal** 的持久文件入口，更像未接通或遗留的恢复尝试，而不是已确认会在该主路径里生效的恢复状态。新一轮再补一条边界证据：`PersistentContextModuleState.GetPinnedContextScope`、`ContextChangePinnedContext.GetPinnedScope` / `GetMentionedScope` 的当前 xref 仍都只剩 data ref；而真正带 `ContextScopeItem` 检索语义的是独立 RPC `language_server.(*Server).GetMatchingContextScopeItems`，其主链当前更像 `CancelTokenManager.StartRequest -> getOpenFilesUris/getActiveFileUri -> workspace files/dirs -> MatchQueryStringWithPriority(ContextScopeItem)`。配套地，`shared.WorkspaceRelativePathsFromPathScopeItem` 的当前唯一稳定 code caller 也只是 `chat.pathScopeItemToDisplayString`。因此当前更稳的说法应是：**pinned scope 的查询/展示能力与 chat prompt / context telemetry 主链仍是分离的**，不要把这套 scope-item 检索辅助误写成 `is_in_pinned_scope` 或 `RecordPinnedContext` 已闭环的发送链。

## 上下文相关请求体速览

这几类对象名字都带 `cache` / `context`，但静态上应明确分开：

- **completion / command cache 的本地缓存对象**：`getCachableContext` 与 `DocumentCacheState.RefreshCacheStateSync/Async` 最终复用 `context_module_pb.ContextModuleResult`，不是单独的网络 request。completion cache 当前稳定写入 `retrieved_cci_with_subranges(+0x08..+0x18)`、`active_document(+0x20)`、`open_documents(+0x40..+0x50)`；chat 侧 `GetCurrentContextModuleResultsForChatMessages` 复用同一对象，但偏向 `retrieved_cci_with_subranges`、`active_document`、`local_node_state(+0x30)`。
- **prompt cache 控制位**：真正闭环的是 `ChatMessagePrompt.prompt_cache_options(+0x60)`，并由 `generator.setCacheBreakpoint` / `CumulativePromptHandler.SetPersistentCachedContext` / `FetchCachedContextAndRefreshDecision` 把 `type` 置成 `1 = EPHEMERAL`。请求顶层 `GetChatMessageRequest.system_prompt_cache_options(+0x80)` 与 `GetStreamingModelAPITextCompletionRequest.system_prompt_cache_options(+0x28)` 的 schema / getter 已确认存在，但主 build path 仍未见稳定写入。
- **真正发出去的上下文审计请求体**：`RecordContextRefreshRequest` 承载 `refresh_reason / did_refresh / current_document_* / latency_ms / state_update_latency_ms / code_context_counts / local_codebase_queries / context_module_stats_json / refresh_error`；`RecordContextToPromptRequest` 承载 `prompt_user / chat_message_id / retrieved_code_context_item_metadata / latency_ms / timestamp / cortex_state / prompt_id`；`RecordPinnedContextRequest` 承载 `scope / previous_scope`。
- **`RefreshContextForCacheWithDocument` 的 reason**：送进 `completionRefreshContextHelper` 的仍是常量 `1`，也就是 `ContextRefreshReason.AUTOCOMPLETE`。
- **workspace-local `context_state` 文件**：`NewContextModuleFromWorkspace` 会尝试读取工作区下的 `context_state` 并 `proto.Unmarshal(*context_module_pb.PersistentContextModuleState)`；当前已确认其持久字段至少有 `pinned_guideline(+0x08)` 与 `pinned_context_scope(+0x10)`。这条链未见 `Marshal/Save` 主链，也不是对外网络请求。
- **与浏览器 / 终端快照的边界**：`running_terminal_commands` / `browser_state_snapshot` 只在 `documentsToCmResult` 这类聊天上下文路径上出现；completion cache 热路径 `getCachableContext -> refreshAndFetchCcis -> GetRelevantCCIs` 仍未引出这两个字段。因此上下文缓存更偏代码/文档 bundle，而不是浏览器页面或宿主机设备快照。

## 2API 缓存模拟策略

| 场景 | 原版行为 | 2API 模拟 |
|------|---------|----------|
| 首次请求 | forceRefresh 阻塞 | 同步调用后端，缓存结果 |
| TTL 内 | 返回缓存 | 返回缓存 |
| TTL 过期 | 返回 stale + 异步刷新 | 返回缓存 + 后台刷新 |
| token 变更 | ClearAndRefresh 5 个缓存 | 清空缓存，下次请求同步刷新 |
| 刷新失败 | 保留旧数据 | 保留旧数据 |

**5 个缓存的刷新调用频率：**
- `fetchAvailableModels`：每 5 分钟 **POST**（含 project 请求体）
- `fetchPeopleInfo`：每 5 分钟 GET
- `fetchUserInfo`：每 5 分钟 **POST**（2026-03-12 live 样本请求体为 `{}`；历史 startup-style 样本见 `docs/14-capture-findings.md`）
- `fetchLoadCodeAssistResponse`：每 5 分钟 POST（含 ide_type=9）
- `fetchAdminControls`：每 5 分钟 **POST**（2026-03-12 live 请求体为 `{"project":"..."}`，响应体当前样本为 `{}`）
- 运行时 harness 已补到：`fetchLoadCodeAssistResponse / fetchUserInfo / fetchAvailableModels` 都属于 startup-layer，请求面摘要统一见 `docs/11-2api-checklist.md` 的“当前已由运行时 harness 覆盖”表。
