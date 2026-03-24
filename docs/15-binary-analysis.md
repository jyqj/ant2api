# Go Language Server 二进制逆向分析

> 来源: 对 `language_server_macos_arm` 的静态分析
> 二进制路径: `/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/bin/language_server_macos_arm`
> 大小: 145MB | 格式: Mach-O ARM64

---

## 1. 构建信息

| 项目 | 值 |
|------|-----|
| Go 版本 | `go1.27-20260209-RC00 cl/867831283 +86f7959aa6 X:fieldtrack,boringcrypto,simd` |
| 构建类型 | Internal Google build（无公开 Go module 版本，已 strip） |
| 源码路径 | `google3/third_party/jetski/language_server/` |

**说明**: 此为 Google 内部 Blaze 构建，使用 `fieldtrack`、`boringcrypto`（FIPS 兼容）、`simd` 等标志。

主 Go 二进制可直接从压缩镜像中 carve：解开外层 `bzip2` 后，主 Mach-O 位于原始镜像 `0x13ba5400`，文件尺寸 `0x9085240`（≈151.5MB），`file` 识别为 `Mach-O 64-bit executable arm64`。Ghidra 12 headless 会报 `Untested Go version [1.27.0]`，且 `GoRttiMapper` 提示 `Missing Go bootstrap type info, unable to extract Go RTTI info`；`moduledata/types/rtype` 一类自动类型恢复不能只依赖内建 Go 分析器。

---

## 2. Core 头勘误

### CodeAssist 主链

- `codeassistclient.(*CodeAssistClient).setHeaders` (`0x1014eefd0`) 静态确认的是 `User-Agent = fmt.Sprintf("%s/%s %s/%s", "antigravity", <metadata_version>, "darwin", "arm64")`
- 同函数仅在 `POST` 时追加 `Content-Type: application/json`
- `x-goog-api-client` key (`0x102055982`) 的 xref **没有**落到 `codeassistclient.setHeaders`

### 二进制里另有两条 Google 库头

- `googleapi/internal/gensupport.SetHeaders` (`0x100fe7f00`) → `gl-go/<goVer> gdcl/0.261.0`
- `cloud.google.com/go/bigquery/v1/bigquery.init` (`0x101095a40`) → `gl-go/<goVer> gccl/1.72.0`
- `gensupport.(*ResumableUpload).doUploadRequest` (`0x100fe83c0`) 还会构造 `gccl-invocation-id/%s gccl-attempt-count/%d`

### Node.js 对照

从抓包获取的 Node.js 扩展对应值：

```
gl-node/22.21.1
```

---

## 3. API 端点（全部 6 个确认）

### Internal 风格路径

| 端点 | 用途 |
|------|------|
| `/v1internal:loadCodeAssist` | 加载代码助手配置 |
| `/v1internal:fetchAvailableModels` | 获取可用模型列表 |
| `/v1internal:streamGenerateContent` | 流式生成内容 |
| `/v1internal:generateContent` | 非流式生成内容 |
| `/v1internal:streamGenerateChat` | 流式聊天生成 |
| `/v1internal:recordCodeAssistMetrics` | 记录代码助手指标 |

### Vertex AI 风格路径

```
/{$api_version}/{model=projects/*/locations/*/publishers/*/models/*}:generateContent
/{$api_version}/{model=projects/*/locations/*/endpoints/*}:generateContent
```

`streamGenerateContent` 使用相同路径模式。

---

## 4. Proto 包结构

| 包路径 | 说明 |
|--------|------|
| `exa.codeium_common_pb` | 主公共 proto 包 |
| `google3/third_party/jetski/api_server_pb/api_server_go_proto` | API 服务 |
| `google3/third_party/jetski/extension_server_pb/extension_server_go_proto` | 扩展服务 |
| `google3/third_party/jetski/index_pb/index_go_proto` | 索引 |
| `google3/third_party/jetski/seat_management_pb/seat_management_go_proto` | 席位管理 |
| `google3/third_party/jetski/user_analytics_pb/user_analytics_go_proto` | 用户分析 |
| `google3/third_party/jetski/language_server/code_assist_client/codeassistclient` | 代码助手客户端 |

---

## 4.5 raw descriptor 提取

通过 Ghidra 定位到两个 `rawDescGZIP.func1`：

- `metrics.proto`: `0x100710500` → `CompressGZIP(&UNK_10220a3ca, 0x1adc, 0x1adc)`
- `cloudcode.proto`: `0x1007105a0` → `CompressGZIP(&DAT_10226f083, 0x77d7, 0x77d7)`

由于 `__TEXT` 段 `vmaddr = 0x100000000` 且 `fileoff = 0`，可直接按 `file_offset = vmaddr - 0x100000000` 从二进制提取原始 `FileDescriptorProto`。解析结果：

- `google/internal/cloud/code/v1internal/metrics.proto`
- `google/internal/cloud/code/v1internal/cloudcode.proto`

这一步直接解决了三类旧盲区：

- `InlineCompletionOffered.CompletionMode` 真值：`UNKNOWN / LANGUAGE_CLIENT / TYPEOVER / TYPEOVER_NEWLINE / TRANSFORM_CODE`
- `CompletionMethod` 真值从旧文档的 3 个值修正为 5 个值
- `GenerateChatRequest` field `1-15` 精确字段号、类型、JSON name 全部落地

## 4.6 `request_id` 静态写入点

这一轮在二进制层只保留五条关键证据：

- `(*GenerateContentRequest).GetRequestId` (`0x1014dbc90`) 读取 `[x0,#0x18]`
- `StreamGenerateContent` (`0x1014eb5a0`) 会在 `%v/%v` 与 `%v/%v/%v/%v` 之间切换，并把格式化后的 ID 写入 `+0x18/+0x20`
- 全局 `DAT_108eb3ed0` 同时被 `map.init.0` / `StreamGenerateContent` / `GetImageGeneration` 引用；对 `StreamGenerateContent`，它至少参与**首段归一化相关逻辑**：先尝试把请求对象 `+0x30/+0x38` 归一化，miss 时保留原字符串；对经 `BuildGenerateContentRequest` 进入的 caller，这个字符串来自 `chat_model_name -> model_name` fallback。**但这不是当前 1.20.5 live 的 request_id 前缀规则**。
- `GetImageGeneration` (`0x1014ed970`) 构造 helper 对象时会把 `+0x60/+0x68` 明确写成 `image_gen`，并继续走 `%v/%v/%v/%v`
- `getStreamingTextCompletion-range1` (`0x1014e7160`) 里的纯 UUID 分支属于**流式 `ChatToolCall.id` fallback**，不属于请求侧 `request_id` 主路径
- `0x10209a546` 实际落在 `agent-model` 字面量内，不再作为 `agent-<uuid>` 的静态证据

> **live 纠偏：** 上述内容只保留为函数级静态证据。2026-03-12 的真实抓包里，`request_id` 前缀直接等于 `requestType`（`agent/tab/tab_jump/checkpoint`），因此这里不能再单独拿静态归一化表去覆盖当前 live 结论。

规范层结论已前移到 `docs/02-authentication.md` 第 9 节；本章只保留函数级证据，不再重复展开行为总结。

---

## 5. 枚举定义（完整）

### MODEL_PROVIDER

`MODEL_PROVIDER_UNSPECIFIED`, `MODEL_PROVIDER_ANTHROPIC`, `MODEL_PROVIDER_ANTIGRAVITY`, `MODEL_PROVIDER_DEEPSEEK`, `MODEL_PROVIDER_GOOGLE`, `MODEL_PROVIDER_OPENAI`, `MODEL_PROVIDER_XAI`

### MODEL_TYPE

`MODEL_TYPE_UNSPECIFIED`, `MODEL_TYPE_CHAT`, `MODEL_TYPE_COMPLETION`, `MODEL_TYPE_EMBED`, `MODEL_TYPE_QUERY`

### CompletionMethod

`COMPLETION_METHOD_UNKNOWN`, `COMPLETION_METHOD_GENERATE_CODE`, `COMPLETION_METHOD_COMPLETE_CODE`, `COMPLETION_METHOD_TRANSFORM_CODE`, `COMPLETION_METHOD_AUTOMATIC_GENERATION`

### CompletionMode

`UNKNOWN`, `LANGUAGE_CLIENT`, `TYPEOVER`, `TYPEOVER_NEWLINE`, `TRANSFORM_CODE`

### COMPLETION_TYPE

`COMPLETION_TYPE_UNSPECIFIED`, `COMPLETION_TYPE_SINGLE`, `COMPLETION_TYPE_MULTI`, `COMPLETION_TYPE_CASCADE`, `COMPLETION_TYPE_INLINE_FIM`

### COMPLETION_SOURCE

`COMPLETION_SOURCE_UNSPECIFIED`, `COMPLETION_SOURCE_CACHE`, `COMPLETION_SOURCE_NETWORK`

### CHAT_INTENT

`CHAT_INTENT_UNSPECIFIED`, `CHAT_INTENT_CODE_BLOCK_REFACTOR`, `CHAT_INTENT_FAST_APPLY`, `CHAT_INTENT_GENERATE_CODE`, `CHAT_INTENT_GENERIC`

### IDE_TYPE

`IDE_TYPE_UNSPECIFIED`, `IDE_TYPE_ANTIGRAVITY`, `IDE_TYPE_JETSKI`, `IDE_TYPE_PLUGINS`

### PROVIDER_SOURCE

`0=PROVIDER_SOURCE_UNSPECIFIED`, `1=PROVIDER_SOURCE_AUTOCOMPLETE`, `4=PROVIDER_SOURCE_COMMAND_GENERATE`, `5=PROVIDER_SOURCE_COMMAND_EDIT`, `6=PROVIDER_SOURCE_SUPERCOMPLETE`, `7=PROVIDER_SOURCE_COMMAND_PLAN`, `9=PROVIDER_SOURCE_FAST_APPLY`, `10=PROVIDER_SOURCE_COMMAND_TERMINAL`, `11=PROVIDER_SOURCE_TAB_JUMP`, `12=PROVIDER_SOURCE_CASCADE`

### COMMAND_REQUEST_SOURCE

`0=COMMAND_REQUEST_SOURCE_UNSPECIFIED`, `1=COMMAND_REQUEST_SOURCE_DEFAULT`, `7=COMMAND_REQUEST_SOURCE_PLAN`, `10=COMMAND_REQUEST_SOURCE_SUPERCOMPLETE`, `12=COMMAND_REQUEST_SOURCE_FAST_APPLY`, `13=COMMAND_REQUEST_SOURCE_TERMINAL`, `14=COMMAND_REQUEST_SOURCE_TAB_JUMP`, `16=COMMAND_REQUEST_SOURCE_CASCADE_CHAT`

### MODEL_ALIAS

`MODEL_ALIAS_UNSPECIFIED`, `MODEL_ALIAS_AUTO`, `MODEL_ALIAS_CASCADE_BASE`, `MODEL_ALIAS_RECOMMENDED`, `MODEL_ALIAS_SHAMU`, `MODEL_ALIAS_SWE_1`, `MODEL_ALIAS_SWE_1_LITE`, `MODEL_ALIAS_VISTA`

### MODEL_PRICING_TYPE

`MODEL_PRICING_TYPE_UNSPECIFIED`, `MODEL_PRICING_TYPE_API`, `MODEL_PRICING_TYPE_BYOK`

### AUTOCOMPLETE_SPEED

`AUTOCOMPLETE_SPEED_UNSPECIFIED`, `AUTOCOMPLETE_SPEED_DEFAULT`, `AUTOCOMPLETE_SPEED_FAST`, `AUTOCOMPLETE_SPEED_SLOW`

### CODE_SOURCE

`CODE_SOURCE_UNSPECIFIED`, `CODE_SOURCE_BASE`, `CODE_SOURCE_CODEIUM`, `CODE_SOURCE_UNKNOWN`, `CODE_SOURCE_USER`, `CODE_SOURCE_USER_LARGE`

### INTENT_TYPE

`INTENT_TYPE_UNSPECIFIED`, `INTENT_TYPE_CLEAN_COMMIT`, `INTENT_TYPE_COMMIT_GOAL`, `INTENT_TYPE_DIFF_SEARCH`

### PLAN_MODE / PLAN_STATUS

**PLAN_MODE**: `PLAN_MODE_UNSPECIFIED`, `PLAN_MODE_OFF`

**PLAN_STATUS**: `PLAN_STATUS_UNSPECIFIED`, `PLAN_STATUS_ERROR`, `PLAN_STATUS_INITIALIZED`, `PLAN_STATUS_PLANNED`, `PLAN_STATUS_PLANNING`

### CASCADE_RUN_STATUS

`CASCADE_RUN_STATUS_UNSPECIFIED`, `CASCADE_RUN_STATUS_BUSY`, `CASCADE_RUN_STATUS_CANCELING`, `CASCADE_RUN_STATUS_IDLE`, `CASCADE_RUN_STATUS_RUNNING`

### EDITOR_THEME_TYPE

`EDITOR_THEME_TYPE_UNSPECIFIED`, `EDITOR_THEME_TYPE_DARK`, `EDITOR_THEME_TYPE_HIGH_CONTRAST`, `EDITOR_THEME_TYPE_LIGHT`

### IDE_ACTION

`IDE_ACTION_UNSPECIFIED`, `IDE_ACTION_SAVE`, `IDE_ACTION_SELECTION_CHANGED`, `IDE_ACTION_VISIBLE_RANGES_CHANGED`, `IDE_ACTION_ACTIVE_EDITOR_CHANGED`, `IDE_ACTION_STARTUP`

---

## 6. 模型列表（非 PLACEHOLDER，分类）

### Anthropic 系列

| 模型 | 说明 |
|------|------|
| MODEL_CLAUDE_4_OPUS, MODEL_CLAUDE_4_OPUS_THINKING | Claude 4 Opus |
| MODEL_CLAUDE_4_SONNET, MODEL_CLAUDE_4_SONNET_THINKING | Claude 4 Sonnet |
| MODEL_CLAUDE_4_5_SONNET | Claude 4.5 Sonnet |
| MODEL_CLAUDE_4_5_HAIKU, MODEL_CLAUDE_4_5_HAIKU_THINKING | Claude 4.5 Haiku |
| MODEL_ANTHROPIC_ANTIGRAVITY_RESEARCH, MODEL_ANTHROPIC_ANTIGRAVITY_RESEARCH_THINKING | Antigravity Research |
| Legacy: MODEL_CLAUDE_3_*, MODEL_CLAUDE_3_5_*, MODEL_CLAUDE_3_7_* | 旧版 Claude |
| BYOK 变体: MODEL_CLAUDE_4_OPUS_BYOK, MODEL_CLAUDE_4_SONNET_BYOK 等 | 自带密钥 |

### Google 系列

| 模型 | 说明 |
|------|------|
| MODEL_GOOGLE_GEMINI_2_5_PRO, MODEL_GOOGLE_GEMINI_2_5_FLASH | Gemini 2.5 |
| MODEL_GOOGLE_GEMINI_2_0_FLASH | Gemini 2.0 Flash |
| MODEL_GOOGLE_GEMINI_2_5_FLASH_PREVIEW_04_17, MODEL_GOOGLE_GEMINI_2_5_FLASH_PREVIEW_05_20 | 预览版 |
| MODEL_GOOGLE_GEMINI_2_5_FLASH_PREVIEW_05_20_THINKING | 思考模式 |
| Codenames: MODEL_GOOGLE_GEMINI_COSMICFORGE, HORIZONDAWN, INFINITYJET, NEMOSREEF, ORIONFIRE, PUREPRISM, RAINSONG, RIFTRUNNER | 内部代号 |
| MODEL_GOOGLE_JARVIS_V4S, MODEL_GOOGLE_JARVIS_PROXY | Jarvis |

### OpenAI 系列

| 模型 | 说明 |
|------|------|
| MODEL_CHAT_GPT_4_1_2025_04_14, MODEL_CHAT_GPT_4_1_MINI_2025_04_14, MODEL_CHAT_GPT_4_1_NANO_2025_04_14 | GPT-4.1 系列 |
| MODEL_CHAT_GPT_4_5 | GPT-4.5 |
| MODEL_CHAT_O3, MODEL_CHAT_O3_HIGH, MODEL_CHAT_O3_LOW | O3 系列 |
| MODEL_CHAT_O3_MINI, MODEL_CHAT_O3_MINI_HIGH, MODEL_CHAT_O3_MINI_LOW | O3 Mini |
| MODEL_CHAT_O4_MINI, MODEL_CHAT_O4_MINI_HIGH, MODEL_CHAT_O4_MINI_LOW | O4 Mini |
| MODEL_O3_PRO_2025_06_10, MODEL_O3_PRO_2025_06_10_HIGH, MODEL_O3_PRO_2025_06_10_LOW | O3 Pro |
| MODEL_CODEX_MINI_LATEST, MODEL_CODEX_MINI_LATEST_HIGH, MODEL_CODEX_MINI_LATEST_LOW | Codex Mini |

### DeepSeek 系列

| 模型 | 说明 |
|------|------|
| MODEL_DEEPSEEK_R1, MODEL_DEEPSEEK_R1_FAST, MODEL_DEEPSEEK_R1_SLOW, MODEL_DEEPSEEK_R1_INTERNAL | R1 系列 |
| MODEL_DEEPSEEK_V3, MODEL_DEEPSEEK_V3_INTERNAL, MODEL_DEEPSEEK_V3_0324_INTERNAL | V3 系列 |

### XAI 系列

| 模型 | 说明 |
|------|------|
| MODEL_XAI_GROK_2, MODEL_XAI_GROK_3, MODEL_XAI_GROK_3_MINI_REASONING | Grok 系列 |

### 特殊模型

| 模型 | 用途 |
|------|------|
| MODEL_ARMOR | 内容过滤 |
| MODEL_GROUNDING | 搜索 grounding |
| MODEL_LIFECYCLER | 生命周期 |
| MODEL_TRAINING, MODEL_GOOGLE_TRAINING_JUDGE, MODEL_GOOGLE_TRAINING_CHECKPOINT | 训练相关 |
| MODEL_GOOGLE_GEMINI_INTERNAL_BYOM | BYOM 特例；缺少 override 时会在聊天/PlannerConfig 路径直接报错；关联对象短串 `LLAMA_WITH_SPECIAL` 还 xref 到 `mquery.NewExternalMQueryProvider`，nested payload 是 `Cascade/Windsurf` prompt 片段。结合 `fetchAvailableModels` 中普通模型也落在 `LLAMA_WITH_SPECIAL` tokenizer 类型下，以及本地 registry 零命中任何 `byom/internal_byom` 别名，这串字面量属于 prompt/templater 或 tokenizer/type 家族，不是外部短名 / UI 名称 |
| MODEL_OPTIMIZER_TESTER | 优化器测试 |

---

## 7. Proto 字段定义（关键请求结构）

### GenerateContent 请求（Vertex AI 风格）

| 字段 | 类型 | Field # | 说明 |
|------|------|---------|------|
| model | bytes | 4 | 模型名称字符串 |
| contents | repeated bytes | - | Content 消息 |
| safety_settings | repeated | 3 | SafetySettings |
| tools | repeated | 2 | 工具定义 |
| tool_config | - | 7/13 | ToolConfig |
| cached_content | - | 5/9 | 缓存内容 |
| generation_config | - | 可能存在 | 生成配置 |

### Code Assist 请求字段

| 字段 | 类型 | Field # | 说明 |
|------|------|---------|------|
| cursor_offset | varint | 2/6 | 光标偏移 |
| absolute_path | bytes | 1/3/4 | 绝对路径 |
| relative_path | bytes | 1/2/3/5/6 | 相对路径 |
| insert_spaces | varint | 2 | 是否插入空格 |
| instructions | bytes | 1/6 | 指令 |
| prompt_length | varint | 4/7 | 提示长度 |
| prompt_tokens | varint | 5/13 | 提示 token 数 |
| prompt_format | bytes | 1 | 提示格式 |
| request_type | bytes | 7 | JSON key: `requestType` |
| model | bytes / enum | 15 | 字符串或 `exa.codeium_common_pb.Model` 枚举 |
| model_config | - | 12/27 | 模型配置 |
| chat_messages | repeated | 1/3/10 | 聊天消息 |
| context_items | repeated | 1/4 | 上下文项 |
| api_key / api_key_config / api_key_string / api_key_secret | - | - | API 密钥相关 |

### Response 字段

| 字段 | 说明 |
|------|------|
| generate_content_response (bytes, field 1) | 实际响应内容，JSON key: `generateContentResponse` |

---

## 8. 语言枚举（LANGUAGE_*）

完整列表：

`UNSPECIFIED`, `APEX`, `ASSEMBLY`, `ASTRO`, `BLADE`, `C`, `CLIENT`, `CLOJURE`, `CMAKE`, `COBOL`, `COFFEESCRIPT`, `CRYSTAL`, `CSHARP`, `CUDACPP`, `DART`, `DOCKERFILE`, `ELIXIR`, `EMACS_LISP`, `ERLANG`, `FORTRAN`, `FREEFORM`, `FSHARP`, `GDSCRIPT`, `GO`, `GRADLE`, `GROOVY`, `HACK`, `HANDLEBARS`, `HASKELL`, `HTML`, `JAVA`, `JAVASCRIPT`, `JSON`, `JULIA`, `KOTLIN`, `LATEX`, `LESS`, `LISP`, `M68KASSEMBLY`, `MAKEFILE`, `MARKDOWN`, `MARKDOWN_INLINE`, `MATLAB`, `MAVEN`, `MUMPS`, `OBJECTIVEC`, `OBJECTIVECPP`, `OCAML`, `OCAML_INTERFACE`, `PASCAL`, `PBTXT`, `PERL`, `PLAINTEXT`, `POWERSHELL`, `PROLOG`, `PROTOBUF`, `PYTHON`, `R`, `RUBY`, `RUST`, `SASS`, `SCALA`, `SCSS`, `SHELL`, `SOLIDITY`, `STARLARK`, `SVELTE`, `SWIFT`, `TOML`, `TREE_SITTER_QUERY`, `TYPESCRIPT`, `UNIXASSEMBLY`, `VIMSCRIPT`, `VISUALBASIC`, `WEBASSEMBLY`, `YAML`

---

## 9. 对 2API 实现的影响

基于以上分析，对 2API 代理的实现建议：

| 项目 | 建议 |
|------|------|
| X-Goog-Api-Client | 启动层 `loadCodeAssist / onboardUser / fetchAvailableModels / fetchUserInfo` 使用 `gl-node/22.21.1`；核心/控制面不硬编码 `gl-go/{go_version} gccl/{cloud_sdk_version}` |
| API 端点 | 核心 `/v1internal:*` 路径集合已确认，代理需按 `docs/01-architecture.md` / `docs/08-rpc-endpoints.md` 支持 |
| Model 枚举 | Proto 中的 Model 枚举值为规范标识符，2API 需建立映射表 |
| 响应包装 | JSON 使用 `generateContentResponse` 作为 key |
| CompletionMethod / CompletionMode | 已由 raw descriptor 更正为 5 值 / 5 值 |
| Model 别名 | 请求中可能出现 AUTO、RECOMMENDED、CASCADE_BASE 等别名 |
| 内部代号模型 | 二进制中可见 COSMICFORGE、HORIZONDAWN 等内部代号，可能尚未对用户开放 |
