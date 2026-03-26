# 包参考（`pkg/`）

以下为各包职责与主要公开类型；细节以源码为准。

## `pkg/crew`

**编排核心**：`Crew`、`Agent`、`Task`、`Process`、`Kickoff`。

| 类型 / 函数 | 说明 |
|-------------|------|
| `Crew` | `Agents`、`Manager`、`Tasks`、`Process`、`Provider`、`Model`、`Loop`；可选 `Bus`、`Memory`、`Knowledge`、`KnowledgeRetrieveLimit`、`InputFiles` |
| `Crew.Kickoff(ctx)` | 执行一轮编排，返回 `*CrewOutput` |
| `Crew.Verbose(bool)` | 任务级控制台风格日志 |
| `Agent` | `Role`、`Goal`、`Backstory`、`AllowDelegation`、`Tools`、`Skills`；可选 `Model`、`Temperature`、`MaxToolRounds` 覆盖 |
| `Task` | `Description`、`ExpectedOutput`、`Agent`、`InputFiles`、`Context`、`ShouldRun`、`OutputPath`、`Guardrail` |
| `Process` | `sequential`、`hierarchical`、`parallel`（见 `process.go`） |
| `CrewOutput` / `TaskOutput` | 聚合结果；`CrewOutput.Raw()` 拼接文本 |

**委派**：层级模式下内置工具名为 `xagent_delegate_work`（见 `delegation.go`）。顺序模式下若 `AllowDelegation` 且存在同伴 Agent，亦可委派。

**并行模式**：`Task.Context` 定义依赖图；同层任务可并发执行；要求 `Provider.Gen`（及流式路径若启用）对并发调用安全。不可与 `Crew.Manager` 同时使用。

## `pkg/llm`

**大模型桥接**：`Provider`、`LoopConfig`、`RunToolLoop`。

| 类型 | 说明 |
|------|------|
| `Provider` | `Gen`、`GenStream`、`Params`、`Options`、`UserMsg`、`AssistantMsg`、`ToolDef`/`Tool`、`Texts` — 对齐 xai 子集 |
| `LoopConfig` | `Model`、`System`、`MaxToolRounds`、`Temperature`、`MaxOutputTokens`、`Callbacks`、`Stream`、`AgentDisplayName` |
| `RunToolLoop` | 多轮工具循环；流式时通过 `GenStream` 与 `IsStreamTextDelta` 聚合文本与最终 tool 帧 |
| `ToolHandler` | `(ctx, name, args) -> JSON` |

`pkg/llm/xaiprovider` 提供与 goplus/xai 对接的适配（若使用）。

## `pkg/tools`

| 类型 | 说明 |
|------|------|
| `Tool` | `Name`、`Description`、`Parameters`（JSON Schema）、`Run` |
| `Register` | 在 `Provider` 上定义工具并返回名称列表与合并的 `ToolHandler`；`schemaSeen` 用于多轮注册避免重复 `ToolDef` |

## `pkg/tools/builtin`

| 工具名 | 作用 |
|--------|------|
| `read_file` | 读 UTF-8 文本文件 |
| `write_file` | 写文本文件 |

## `pkg/tools/mcpclient`

通过 **MCP 客户端**连接外部 stdio 进程，将远端 `tools/list` 转为 `[]tools.Tool`，供 `Register` 使用（具体 API 见 `client.go`）。

## `pkg/inputs`

| 类型 | 说明 |
|------|------|
| `FileInput` | 三选一：`Path`、`URL`、`Data`+`MIME`；校验与物化后与 xai `MsgBUilder` 组装多模态消息 |

## `pkg/skills`

| 类型 / 函数 | 说明 |
|-------------|------|
| `Skill` | `Name`、`Description`、`Body` |
| `ParseSKILLMarkdown` | 解析带可选 YAML frontmatter 的 `SKILL.md` |
| `DiscoverTree` | 扫描子目录下 `SKILL.md` |
| `PromptSection` | 将多个 Skill 格式化为系统提示追加段 |

## `pkg/knowledge`

| 类型 | 说明 |
|------|------|
| `Chunk` | `Content`、`Source` |
| `Retriever` | `Retrieve(ctx, query, limit)` |
| `MemoryRetriever` | 从 `GetAll` 回调适配为简单检索演示 |

## `pkg/memory`

| 类型 | 说明 |
|------|------|
| `Store` | `Put` / `Get` |
| `InMemory` | 线程安全的进程内实现 |

另有基于文件的 JSON 存储实现（见包内 `file_json.go`），用于持久化演示。

## `pkg/events`

| 类型 | 说明 |
|------|------|
| `Bus` | `On`、`OnAny`、`Emit` |
| `Event` | `Name`、`Data` |

`pkg/events/llm_callbacks.go` 等可将 LLM 步骤回调转发到 `Bus`。

## `pkg/flow`

| 类型 | 说明 |
|------|------|
| `Flow` | `Name`、`Steps`、`Bus`；`Run` 顺序执行 |
| `Context` | `Data map[string]any`；`SaveJSON` / `LoadJSON` |
| `StepIf` | 条件分支 |

可与 `crew` 组合：例如在 `Flow` 某步中构造 `Crew` 并 `Kickoff`。

---

**模块路径**：`github.com/sunqirui1987/xagent/pkg/...`（与根 `go.mod` 一致）。
