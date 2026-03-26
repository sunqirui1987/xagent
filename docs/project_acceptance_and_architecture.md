# 项目验收与架构说明

本文档面向仓库维护者与二次开发者，说明 **xagent** 当前可交付边界、核心架构、验收结果、测试覆盖率以及后续建议。快速上手请先看仓库根目录 [`README.md`](../README.md)，包级说明见 [`packages.md`](./packages.md)，CLI 细节见 [`cli.md`](./cli.md)。

---

## 1. 项目定位

`xagent` 是一个使用 Go 实现的多智能体编排层，重点覆盖以下能力：

- 多 Agent / 多 Task 编排
- 顺序、层级、并行三种执行流程
- LLM function calling 工具循环
- Skills / Knowledge / Memory / Events 等配套能力
- 本地工具与 MCP 子进程工具接入
- 面向示例和演示的 `cmd/xagent` CLI

它更接近一个 **轻量级、可嵌入、可读源码的 agent orchestration framework**，而不是带完整平台能力的生产级 AI 平台。

---

## 2. 验收结论

### 总体结论

当前仓库在“开发可用、可继续扩展”的标准下，**验收通过**。

已经验证的结论：

- `cmd/xagent` 可以正常构建并输出版本
- `pkg/crew` 的顺序、层级、并行主路径可测试
- 工具注册、工具冲突检测、MCP 客户端桥接可测试
- `pkg/inputs` 的本地/远程文件物化与超时路径可测试
- `pkg/memory` 的文件持久化错误已不再被吞掉
- `pkg/skills` 的解析与目录发现现在有直接单测覆盖

### 当前质量判断

- 作为本地开发框架、教学示例、内部原型库：可直接使用
- 作为需要稳定回归的基础库：当前状态良好
- 作为高强度生产基础设施：仍建议补更多 provider 集成测试、真实 demo 冒烟和更严格的错误观测

---

## 3. 本次验收命令与结果

本次实际执行并通过的命令：

```bash
go test ./...
go test -race ./pkg/skills ./pkg/tools/mcpclient
go test -cover ./pkg/skills ./pkg/tools/mcpclient
go test -coverprofile=/tmp/xagent.cover ./...
```

补充说明：

- `pkg/skills` 覆盖率：`95.2%`
- `pkg/tools/mcpclient` 覆盖率：`85.2%`
- 全仓总覆盖率：`64.0%`

当前仍为 `0%` 或明显偏低的区域，主要集中在：

- `cmd/xagent/internal/demoruns`
- `pkg/llm` 的流式与错误边界
- `pkg/flow/crew_step.go`
- `cmd/xagent/internal/demolib.ProviderFromEnv`

---

## 4. 核心架构

### 4.1 分层视角

从依赖关系看，项目可以理解为 4 层：

| 层级 | 主要目录 | 作用 |
|------|----------|------|
| CLI / Demo 层 | `cmd/xagent` | 提供 `version`、`demo` 和示例运行入口 |
| 编排层 | `pkg/crew`、`pkg/flow` | 定义 Agent、Task、Process、执行依赖图 |
| LLM / Tool 层 | `pkg/llm`、`pkg/tools`、`pkg/tools/mcpclient` | 管理模型调用、工具注册、工具执行 |
| 上下文能力层 | `pkg/skills`、`pkg/knowledge`、`pkg/memory`、`pkg/inputs`、`pkg/events` | 提供技能、知识、记忆、附件、事件总线 |

### 4.2 执行主链路

一次典型运行大致如下：

1. `cmd/xagent/main.go` 解析命令行参数
2. Demo 场景构造 `crew.Crew`
3. `Crew.Kickoff(ctx)` 按 `Process` 进入顺序 / 层级 / 并行路径
4. 当前任务的 Agent 组装系统提示、用户消息、Skills、Knowledge、InputFiles
5. `pkg/tools.Register` 将可用工具注册到 provider
6. `pkg/llm.RunToolLoop` 执行多轮模型生成与工具调用
7. 输出经过 Guardrail / 文件写入 / Memory 持久化
8. 聚合成 `CrewOutput`

---

## 5. 三种编排模式

### 5.1 Sequential

`sequential` 为默认线性执行流程：

- 任务按顺序逐个运行
- 默认可看到前置任务输出
- `Task.Context` 可显式裁剪上下文
- 适合“调研 -> 归纳 -> 写作”这一类串行链路

### 5.2 Hierarchical

`hierarchical` 使用经理 Agent 统一调度：

- 经理拥有委派工具 `xagent_delegate_work`
- 当前实现已修正为“绑定原始任务描述和指定专家”
- 避免经理在多轮改写任务时丢掉数字、参数或约束
- 更适合“管理者统筹 + 专家执行”的角色结构

### 5.3 Parallel

`parallel` 依赖 `Task.Context` 定义依赖图：

- 同一 wave 内可并发运行
- 依赖满足后才进入下一层
- Memory 持久化失败现在会被正确向上返回
- 对 provider 并发安全有更高要求

---

## 6. 关键包说明

更完整的包职责见 [`packages.md`](./packages.md)，这里仅列最关键的几个：

| 包 | 关键职责 |
|----|----------|
| `pkg/crew` | 编排核心，负责任务调度、委派、上下文拼接、输出落盘 |
| `pkg/llm` | LLM provider 抽象和工具循环 |
| `pkg/tools` | 本地工具定义与 provider 注册 |
| `pkg/tools/mcpclient` | 将外部 MCP stdio 服务桥接为本地 `tools.Tool` |
| `pkg/inputs` | 路径 / URL / 原始字节附件转消息内容 |
| `pkg/memory` | 进程内与文件型记忆存储 |
| `pkg/skills` | `SKILL.md` 解析、目录发现、系统提示拼装 |
| `pkg/knowledge` | 轻量检索接口与简单实现 |
| `pkg/events` | 事件总线与 LLM 回调桥接 |
| `pkg/flow` | 更通用的步骤流执行模型 |

---

## 7. 测试覆盖现状

下面列出当前最值得关注的覆盖率数据：

| 包 | 覆盖率 |
|----|--------|
| `cmd/xagent` | `79.7%` |
| `pkg/crew` | `72.8%` |
| `pkg/inputs` | `69.8%` |
| `pkg/memory` | `83.0%` |
| `pkg/skills` | `95.2%` |
| `pkg/tools` | `90.0%` |
| `pkg/tools/mcpclient` | `85.2%` |
| 全仓总计 | `64.0%` |

### 本轮新增覆盖内容

#### `pkg/skills`

已补齐：

- `SKILL.md` 无 frontmatter 解析
- BOM + YAML frontmatter 解析
- closing fence 缺失错误
- `DiscoverTree` 目录扫描与默认名称回填
- `PromptSection` 拼接输出

#### `pkg/tools/mcpclient`

已补齐：

- `listToolsPaged` 跨页拉取
- `schemaToJSON` 默认 schema 与正常 schema
- `callResultToJSON` 文本、结构化结果、错误标记
- `ConnectCommand` 真实 stdio MCP 子进程桥接测试

这意味着 `mcpclient` 不再只是“靠阅读代码判断可用”，而是具备了真实桥接回归保障。

---

## 8. 已完成的关键修复

除测试补齐外，当前仓库还已经包含以下重要修复：

### 8.1 层级委派参数不再丢失

修复前：

- manager 会不断“重新理解并转述任务”
- specialist 容易拿不到原始参数
- 典型症状就是反复追问数字，任务看起来像“卡死”

修复后：

- hierarchical 会直接绑定原始 task 描述与 specialist
- specialist 若参数已在任务中，应直接执行，不再反问

### 8.2 工具重名冲突不再静默吞掉

修复前：

- 多个 agent 的同名工具可能被错误合并

修复后：

- 发现重名时直接报错，要求改名或命名空间化

### 8.3 文件型 memory 持久化错误不再被吞

修复前：

- `Put` 落盘失败时，调用方可能感知不到

修复后：

- `memory.Store.Put` 返回 `error`
- 顺序和并行路径都会把 memory 写失败向上抛出

### 8.4 CLI 与远程输入路径更可测试

已完成：

- `cmd/xagent` 支持注入依赖，便于纯单测
- `pkg/inputs` 远程 URL 使用明确 timeout 客户端
- 增加了远程成功、非 200、超时等场景测试

---

## 9. 剩余风险与建议

当前最值得继续投入的方向：

### 高优先级

- 给 `cmd/xagent/internal/demoruns` 增加 demo 级构造测试或轻量冒烟测试
- 补 `pkg/llm` 流式分支和错误回调分支
- 补 `pkg/flow/crew_step.go`，避免 flow 与 crew 组合路径成为盲区

### 中优先级

- 为 `ProviderFromEnv` 增加环境变量矩阵测试
- 为 `pkg/inputs` 继续补充二进制 MIME 分支
- 为 `pkg/memory/file_json.go` 增加损坏文件恢复场景测试

### 低优先级

- 增加 benchmark，观察并行波次和工具循环开销
- 在 docs 中补更具体的“扩展一个自定义 Tool / Skill / MCP 服务”的教程

---

## 10. 适用场景建议

适合：

- 本地 agent 原型验证
- 多角色任务流实验
- 轻量工具调用框架
- CrewAI 风格工作流的 Go 版本实现

不适合直接裸用的场景：

- 强 SLA 的大规模生产编排平台
- 对审计、追踪、权限、观测要求极高的企业级系统
- 需要完整 MCP server / marketplace / hosted runtime 能力的平台化场景

---

## 11. 最终结论

如果把目标定义为“一个可运行、可测试、可继续演进的 Go 多智能体框架”，当前仓库已经达标，而且关键主链路质量明显好于早期原型状态。

尤其是最近补上的几项工作：

- hierarchical 委派参数绑定修复
- 工具重名冲突修复
- memory 持久化错误传播修复
- CLI / inputs / skills / mcpclient 测试补齐

使这个仓库从“能跑 demo”进一步走到了“可以稳定回归和持续重构”的阶段。
