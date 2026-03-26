# xagent 文档中心

本目录收录 **xagent** 的项目级说明：架构、包职责、命令行与扩展方式。快速上手与环境变量仍以仓库根目录 [`README.md`](../README.md) 为准。

## 文档索引

| 文档 | 内容 |
|------|------|
| [project_acceptance_and_architecture.md](./project_acceptance_and_architecture.md) | 目标边界、架构视图、执行流程、与 CrewAI 能力对照 |
| [packages.md](./packages.md) | `pkg/*` 各包职责与主要类型 |
| [cli.md](./cli.md) | `xagent` 可执行文件：子命令、参数、输出约定 |

## 源码与命令入口

- 库代码：`pkg/`
- CLI：`cmd/xagent/`
- 更细的 `cmd` 树说明：[`cmd/README.md`](../cmd/README.md)

## 版本

当前 CLI `xagent version` 输出为 `0.1.0`（以 [`cmd/xagent/main.go`](../cmd/xagent/main.go) 为准）。
