# xagent

**xagent** 是一个用 Go 编写的多智能体编排层；与大模型的交互通过 [github.com/goplus/xai](https://github.com/goplus/xai) 完成。命令行 `xagent version` 当前输出 `0.1.0`。

---

## 项目文档

### 演示视频

内嵌为 **MP4**（与 [`docs/readme.mov`](docs/readme.mov) 同源录屏，remux 为 `readme.mp4` 便于 `<video>` 播放）。在编辑器里预览 README、或静态页托管时，相对路径通常可直接播放；在 **GitHub / GitLab** 仓库主页若播放器为空，请打开仓库中的 [`docs/readme.mp4`](docs/readme.mp4) 文件页（常见托管商会提供内联预览），或对该文件使用 **Raw / Download** 直链在新标签页播放。

<video controls playsinline preload="metadata" width="100%" style="max-width:720px">
  <source src="docs/readme.mp4" type="video/mp4" />
  当前环境无法内嵌播放，请打开 <a href="docs/readme.mp4"><code>docs/readme.mp4</code></a> 或 <a href="docs/readme.mov"><code>docs/readme.mov</code></a>。
</video>

- 文档索引（`docs` 全文入口）：[`docs/README.md`](docs/README.md)
- 包参考：[`docs/packages.md`](docs/packages.md)
- 命令行：[`docs/cli.md`](docs/cli.md)

---

## 功能概览

- **多智能体编排**：将多个 `Agent` 与有序 `Task` 组合，按 `Process` 策略执行（顺序执行或层级委派）。
- **LLM 桥接**：`pkg/llm` 定义 `Provider` 接口与工具循环 `RunToolLoop`，对接 xai 的 OpenAI 兼容服务。
- **工具调用**：`pkg/tools` 将本地 `Tool` 注册到 Provider，供模型 function calling 使用。
- **可选上下文**：`Task.Context` 可限定后续任务只能看到指定前置任务的输出（用于选择性上下文演示）。
- **Skills / Knowledge**：`Agent.Skills` 将 `pkg/skills` 解析的内容拼进系统提示；`Knowledge`（`knowledge.Retriever`）把检索结果注入任务（及委派子调用）的用户消息。
- **多模态输入（crewai-files 能力子集）**：`Crew.InputFiles` 与 `Task.InputFiles`（[`pkg/inputs`](pkg/inputs)）把本地路径 / URL / 字节编入 **用户消息**：支持常见图片、PDF（经 data URL / `DocURL`）、以及 UTF-8 文本；与 goplus/xai OpenAI Chat Completions 多段 content 对齐。
- **内置与 MCP 工具（crewai-tools 能力子集）**：[`pkg/tools/builtin`](pkg/tools/builtin) 提供 `read_file` / `write_file`；[`pkg/tools/mcpclient`](pkg/tools/mcpclient) 以 **MCP 客户端**（`ConnectCommand` + `github.com/modelcontextprotocol/go-sdk`）将外部进程的 tools/list 映射为 `tools.Tool`。
- **命令行示例**：`xagent demo` 与 `cmd/demos/*` 提供可运行的中文示例。

---

## 环境要求

- Go **1.25+**（以 [`go.mod`](go.mod) 为准）。
- 本地开发时，本仓库的 `go.mod` 使用 `replace` 指向相邻目录的 `xai` 源码；若你的路径不同，需自行调整或改为正式模块版本。

```text
replace github.com/goplus/xai => ../xai
replace github.com/goplus/xai/spec/openai => ../xai/spec/openai
```

---

## 安装与构建

```bash
git clone <你的仓库地址>
cd xagent
go build -o xagent ./cmd/xagent
```

运行测试：

```bash
go test ./...
```

---

## 运行示例所需环境变量

示例通过 [`cmd/xagent/internal/demolib`](cmd/xagent/internal/demolib/demolib.go) 从环境构造 OpenAI 兼容的 `llm.Provider`。

| 变量 | 说明 |
|------|------|
| `XAI_API_KEY` | **必填**。API 密钥。 |
| `OPENAI_BASE_URL` | 可选。未设置时默认使用 `https://api.qnaigc.com/v1/`（仅作本地演示便利，生产环境请显式配置）。 |

示例使用的默认聊天模型 ID 可在各 `main` 或 [`cmd/xagent/main.go`](cmd/xagent/main.go) 中的 `-model` 默认值查看（当前默认为 `deepseek/deepseek-v3.2-251201`）。

---

## 命令行：`xagent`

```text
用法：xagent <version|demo|[示例名]> [参数]
  demo [名称] [-model M] [-v]  — 运行内置示例（默认名称：starter）
  或直接写注册示例名（如 starter），等价于 demo <名称>
    需要环境变量 XAI_API_KEY；可选用 OPENAI_BASE_URL
```

示例：

```bash
export XAI_API_KEY=sk-...
./xagent version
./xagent demo                          # 默认 starter
./xagent starter                       # 与 ./xagent demo starter 相同
./xagent demo selective_context -model "你的模型 ID"
```

若示例名称未知，CLI 会列出当前注册的全部 id（与 `demoruns.Names()` 一致）。

---

## 内置示例一览

逻辑定义在 [`cmd/xagent/internal/demoruns/run.go`](cmd/xagent/internal/demoruns/run.go)。任务与角色文案为中文。

| 示例 id | 说明 |
|---------|------|
| `starter` | 单智能体 + `echo` 工具，验证 API 与工具链。 |
| `sequential_two_agents` | 两名智能体顺序执行：先列要点再写短文（goroutine 主题）。 |
| `selective_context` | 三个顺序任务；第三个仅引用第一个任务的输出，演示 `Task.Context`。 |
| `hierarchical_lead` | **层级模式**：项目负责人委派调研员、撰稿人完成 Go `context.Context` 相关任务。 |
| `hierarchical_short_drama` | **层级 + 多工具**：总导演 +「编剧」（`get_genre_pulse`、`merge_score`）+「现场执导」（`cut_runtime`），短剧班底两任务演示委派。 |

```code
```

推荐直接：

```bash
go run ./cmd/xagent hierarchical_short_drama
```

---

## 架构与核心类型

### 包布局（简要）

| 路径 | 职责 |
|------|------|
| [`pkg/crew`](pkg/crew) | `Agent`、`Task`、执行流程、`Process`、委派与工具合并 |
| [`pkg/llm`](pkg/llm) | `Provider`、`LoopConfig`、`RunToolLoop` |
| [`pkg/tools`](pkg/tools) | `Tool` 定义与 `Register` |
| [`pkg/flow`](pkg/flow) | 基于事件总线的流程步骤（可与编排层组合使用） |
| [`pkg/events`](pkg/events) | 事件总线 |
| [`pkg/memory`](pkg/memory) | 记忆存储抽象 |
| [`pkg/knowledge`](pkg/knowledge) | 知识相关抽象 |
| [`pkg/skills`](pkg/skills) | Skill 相关类型 |
| [`pkg/inputs`](pkg/inputs) | 多模态附件 `FileInput`，拼装 `MsgBuilder` |
| [`pkg/tools/builtin`](pkg/tools/builtin) | 轻量内置工具（读/写文本文件） |
| [`pkg/tools/mcpclient`](pkg/tools/mcpclient) | MCP stdio 子进程工具接入 |
| [`cmd/xagent/internal/demolib`](cmd/xagent/internal/demolib) | 示例用的环境构造（非库核心，随 `cmd/xagent`） |
| [`cmd/xagent/internal/demoruns`](cmd/xagent/internal/demoruns) | 注册并运行各示例 |

### `Agent`

- `Role`、`Goal`、`Backstory`：构成系统提示中的角色描述。
- `Tools`：该智能体可用的本地工具列表。
- `AllowDelegation`：是否允许在提示中声明可委派（与层级协作配合使用）。
- `Skills`：可选；`pkg/skills` 的 `Skill` 列表，经 `PromptSection` 追加到系统提示。
- `Model` / `Temperature` / `MaxToolRounds`：可选指针字段；仅当非 nil（且模型非空、`MaxToolRounds` 为正）时覆盖主编排上的模型与 `Loop` 中的对应项。

### `Task`

- `Description` / `ExpectedOutput`：任务说明与期望输出描述。
- `Agent`：执行该任务的专家智能体（层级模式下由经理通过委派工具调用）。
- `Context`：非空时，仅拼接**列出**的前置任务输出；为空时，默认包含所有前置任务输出（顺序模式）。
- `OutputPath`：非空时，在任务成功生成文本并经 `Guardrail`（若有）处理后，将最终字符串写入该路径。
- `Guardrail`：可选；`(ctx, raw) -> (string, error)`，用于校验或改写模型输出；返回错误则整次 `Kickoff` **整体失败**。
- `InputFiles`：可选；[`inputs.FileInput`](pkg/inputs/file_input.go) 列表，在任务用户消息文本之后追加附件（顺序在 `Crew.InputFiles` 之后）。

### `Process`

定义见 [`pkg/crew/process.go`](pkg/crew/process.go)：

- **`sequential`**：任务按顺序执行，每步使用对应 `Agent`（合并工具后调用 LLM）。
- **`hierarchical`**：每步以经理（`Manager`；若未设置则为 `Agents[0]`）的系统提示为主，通过内置委派机制（`xagent_delegate_work`）让经理调用专家智能体完成子任务。

### 主编排对象

主编排结构体定义在 [`pkg/crew`](pkg/crew)（与包内 `Kickoff` 绑定）。主要字段：`Agents`、`Manager`、`Tasks`、`Process`、`Provider`、`Model`、`Loop`，以及可选的 `Knowledge`、`KnowledgeRetrieveLimit`、`InputFiles`、`Bus`、`Memory`。调用 `Kickoff(ctx)` 启动一轮完整编排，返回聚合输出（示例中通过 `Raw()` 打印）。设置 `Knowledge` 时，每个任务会在用户消息前附加检索块；层级委派子调用会使用委派参数与 context 作为检索查询。`InputFiles` 会在**每条**任务 LLM 调用的用户消息中并入（并行模式同样适用）。

### 与 CrewAI 生态（三能力源）对照

对照的是 **能力**，不是 Python 仓库目录结构。本地可参考 `bak/crewAI-main/lib/{crewai,crewai-files,crewai-tools}`。

| 能力源 | xagent 对应 | 说明 |
|--------|-------------|------|
| **crewai**（core） | `pkg/crew`、`pkg/llm`、`pkg/events`、`pkg/memory`、`pkg/knowledge`、`pkg/skills`、`pkg/flow` | Process、委派、工具循环、Skills/Knowledge 等；不含 LiteAgent、全量 Trace、企业特性 |
| **crewai-files** | `pkg/inputs` + `Crew`/`Task` 字段 | 路径 / URL / 明文的图片、PDF、文本；未实现音视频矩阵与各云厂商上传流水线 |
| **crewai-tools** | `pkg/tools`、`pkg/tools/builtin`、`pkg/tools/mcpclient` | 自定义 `Tool` + 注册为主；少量内置；MCP 为 **client**（stdio 子进程），**不是**把整个 xagent 暴露成 MCP server |

**刻意不做的**：逐文件镜像三个 Python 包、搬运 `crewai-tools` 全部预置集成、完整 MCP 生态对等、将 xagent 作为 MCP server 对外服务。

---

## 在代码中自定义编排（简要步骤）

1. 实现或获取满足 `llm.Provider` 的服务（示例使用 OpenAI 兼容 REST）。
2. 定义 `Agent` 与 `Task`，按需为 `Agent` 配置 `tools.Tool` 并通过 `tools.Register` 与 `RunToolLoop` 接入（框架内在 `Kickoff` 中完成注册与循环）。
3. 设置 `Process` 为 `crew.Sequential` 或 `crew.Hierarchical`，层级模式请设置 `Manager`。
4. 调用 `Kickoff(ctx)`。

更复杂行为（事件、流式输出、记忆）可结合 `pkg/events`、`pkg/llm` 流式 API 与 `pkg/memory` 扩展。

---

## 常见问题

**Q：提示缺少 `XAI_API_KEY`？**  
A：导出密钥后再运行；示例不读取交互式输入。

**Q：如何换模型？**  
A：使用 `-model` 传入你的 xai / 网关所识别的模型 ID。

**Q：层级示例不委派怎么办？**  
A：由模型决定是否调用委派工具；可调高 `LoopConfig.MaxToolRounds` 或改进任务描述；开启 `-v` 查看详细日志。

---

## 许可证与贡献

若仓库根目录尚未附加 `LICENSE`，以你实际声明为准。贡献前建议运行 `go test ./...` 与 `golangci-lint`（若已配置 [`.golangci.yml`](.golangci.yml)）。

---

## 相关链接

- CLI 入口：[`cmd/xagent/main.go`](cmd/xagent/main.go)
- 示例注册与实现：[`cmd/xagent/internal/demoruns/run.go`](cmd/xagent/internal/demoruns/run.go)
- `cmd` 目录说明：[`cmd/README.md`](cmd/README.md)
