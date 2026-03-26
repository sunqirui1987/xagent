# 命令行：`xagent`

可执行入口位于 [`cmd/xagent/main.go`](../cmd/xagent/main.go)。以下为精简说明；维护者级细节（流式与 xai 交互）见 [`cmd/README.md`](../cmd/README.md)。

## 用法

```text
xagent version

xagent demo [示例名] [-model M] [-v] [-stream=true|false]
xagent <示例名> [同上 flags]   # 与 demo <示例名> 等价
```

- 省略示例名时默认为 `starter`。
- **`-model`**：聊天模型 ID；默认值见源码常量 `defaultDemoModel`。
- **`-v`**：详细 crew 日志（stderr）。
- **`-stream`**：默认 `true`。为 true 时模型文本以 SSE 增量写到 stdout；为 false 时结束后整块输出。

## 环境变量

| 变量 | 必填 | 说明 |
|------|------|------|
| `XAI_API_KEY` | 是 | OpenAI 兼容 API 密钥 |
| `OPENAI_BASE_URL` | 否 | 网关 Base URL；未设置时 `demolib` 使用内置演示默认 |

Provider 构造逻辑：[`cmd/xagent/internal/demolib/demolib.go`](../cmd/xagent/internal/demolib/demolib.go)。

## 内置示例 id

注册与实现：[`cmd/xagent/internal/demoruns/run.go`](../cmd/xagent/internal/demoruns/run.go)。

| id | 用途摘要 |
|----|----------|
| `starter` | 单 Agent + 工具链冒烟 |
| `sequential_two_agents` | 两 Agent 顺序 |
| `selective_context` | `Task.Context` 选择性上下文 |
| `hierarchical_lead` | 层级 + 委派 |
| `hierarchical_short_drama` | 层级 + 多工具短剧班底 |

未知示例名时，CLI 在 stderr 列出 `demoruns.Names()` 全部 id。

## 输出约定

| 通道 | 内容 |
|------|------|
| **stdout** | 每个 LLM 步骤前导「现在是「角色名」智能体：」+ 模型正文（流式或非流式） |
| **stderr** | `[xagent]` 前缀日志、工具调用、`-v` 任务边界等 |

仅抓取模型正文示例：

```bash
go run ./cmd/xagent starter 2>/dev/null
```

## 构建

```bash
go build -o xagent ./cmd/xagent
./xagent version
```
