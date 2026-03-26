# cmd 目录说明

`cmd/xagent` 是 **xagent** 可执行入口。与 demo 相关的包在同一目录的 **`internal/`** 下（Go：`internal` 仅允许 `cmd/xagent/...` 树内 import）。

| 路径 | 说明 |
|------|------|
| [`xagent/main.go`](xagent/main.go) | 子命令：`version`、`demo`，或直接写注册示例名 |
| [`xagent/internal/demolib/demolib.go`](xagent/internal/demolib/demolib.go) | 从环境变量构造 `llm.Provider` |
| [`xagent/internal/demoruns/run.go`](xagent/internal/demoruns/run.go) | 注册并运行内置中文 crew 示例（流式 UI、LoopCallbacks） |

---

## 推荐运行方式

在仓库根目录设置 `XAI_API_KEY` 后，**推荐**这样跑 demo（无需先 `build`）：

```bash
export XAI_API_KEY=sk-...
go run ./cmd/xagent starter
```

其它示例把 `starter` 换成 `sequential_two_agents`、`selective_context`、`hierarchical_lead` 即可。

---

## 构建

```bash
go build -o xagent ./cmd/xagent
./xagent version
```

---

## 子命令与用法

```text
xagent version

xagent demo [示例名] [-model 模型ID] [-v] [-stream=true|false]
xagent demo                         # 示例名省略时默认为 starter

xagent <示例名> [参数]               # 与 demo <示例名> 等价，例如：xagent starter
```

- **`-model`**：聊天模型 ID；默认见「默认模型」。
- **`-v`**：crew 任务级详细日志（打到 **stderr**）。
- **`-stream`**：默认 **true**。为 true 时模型**文本**随 SSE **增量**写到 **stdout**，并在段首打印 `── 模型输出 (stdout) ──`；为 false 时不在线打印，结束后一次性输出整段汇总（与旧行为类似）。
- 示例名错误时，在 stderr 列出已注册 id。

含 flag 时若怕歧义，可使用 `demo` 子命令：

```bash
go run ./cmd/xagent demo selective_context -model "你的模型" -v
go run ./cmd/xagent demo starter -stream=false
```

---

## 输出约定：stdout vs stderr（便于分辨「模型」与「框架」）

| 通道 | 内容 |
|------|------|
| **stdout** | 每个 LLM 步骤以 **「现在是「角色名」智能体：」** 开头，随后为模型正文（`-stream=true` 时为流式 chunk；否则整块打印）。 |
| **stderr** | 以 `[xagent]` 前缀为主：LLM 请求轮次、工具调用开始/结束、每轮步骤结束、demo 收尾；`-v` 时的任务开始/结束等。 |

抓取模型原文示例：

```bash
go run ./cmd/xagent starter 2>/dev/null          # 只要模型 stdout
go run ./cmd/xagent starter 1>model.txt 2>log.txt
```

---

## 环境变量

| 变量 | 必填 | 说明 |
|------|------|------|
| `XAI_API_KEY` | 是 | OpenAI 兼容 API 密钥 |
| `OPENAI_BASE_URL` | 否 | 网关 base；未设置时 `demolib` 使用内置演示默认，并自动补全 `/v1/` |

```bash
export XAI_API_KEY=sk-...
# export OPENAI_BASE_URL=https://你的网关/v1
```

---

## 默认模型

见 [`xagent/main.go`](xagent/main.go) 中 `defaultDemoModel`（当前为 `deepseek/deepseek-v3.2-251201`）。

---

## 内置示例（可复制命令）

实现见 [`xagent/internal/demoruns/run.go`](xagent/internal/demoruns/run.go)（相对本目录即 `cmd/xagent/...`）。

### `starter`

```bash
go run ./cmd/xagent starter
go run ./cmd/xagent demo starter
```

### `sequential_two_agents`

```bash
go run ./cmd/xagent sequential_two_agents
go run ./cmd/xagent demo sequential_two_agents -v
```

### `selective_context`

```bash
go run ./cmd/xagent selective_context
go run ./cmd/xagent demo selective_context -model "你的模型ID"
```

### `hierarchical_lead`

```bash
go run ./cmd/xagent hierarchical_lead
go run ./cmd/xagent demo hierarchical_lead -v -model "你的模型ID"
```

### `hierarchical_short_drama`（总导演 + 编剧 + 现场执导）

层级短剧示例：**编剧**（题材脉搏 `get_genre_pulse` + 加权 `merge_score`）与 **现场执导**（片长精剪 `cut_runtime`）。适合观察 stdout 上「现在是『某某』智能体：」分段与 stderr 工具日志。

```bash
go run ./cmd/xagent hierarchical_short_drama
go run ./cmd/xagent demo hierarchical_short_drama -v
```

---

## 已构建二进制

```bash
./xagent starter
./xagent demo hierarchical_lead -v -stream=true
```

---

## Import 路径（扩展 `cmd/xagent` 时）

与 [`go.mod`](../go.mod) 的 `module` 一致，例如：`github.com/sunqirui1987/xagent/cmd/xagent/internal/demolib`。

---

## 流式实现说明（维护者）

- `LoopConfig.Stream`（仓库 [`pkg/llm/provider.go`](../pkg/llm/provider.go)）为 true 时，`RunToolLoop` 走 `GenStream`，文本增量走 `LoopCallbacks.TextDelta`。
- 与 `go.mod` 中 `replace` 的 **goplus/xai** 本地副本：`spec/streamdelta.go`（`IsStreamTextDelta`）、`openai` 包内 `v1StreamChunk.IsStreamTextDelta` 以及 `provider_v1.buildRespIter` 对流式 `tool_calls` 的聚合与最后一帧 `v1Response`。
