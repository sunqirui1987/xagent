// Command xagent 是 xagent 框架的命令行入口。
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/cmd/xagent/internal/demolib"
	"github.com/sunqirui1987/xagent/cmd/xagent/internal/demoruns"
	"github.com/sunqirui1987/xagent/pkg/llm"
)

const defaultDemoModel = "deepseek/deepseek-v3.2-251201"

type cliDeps struct {
	Stdout          io.Writer
	Stderr          io.Writer
	HasDemo         func(string) bool
	DemoNames       func() []string
	ProviderFromEnv func(context.Context) (llm.Provider, error)
	RunDemo         func(context.Context, llm.Provider, string, demoruns.Options) error
}

func main() {
	os.Exit(runCLI(os.Args[1:], defaultCLIDeps()))
}

func defaultCLIDeps() cliDeps {
	return cliDeps{
		Stdout:          os.Stdout,
		Stderr:          os.Stderr,
		HasDemo:         demoruns.Has,
		DemoNames:       demoruns.Names,
		ProviderFromEnv: demolib.ProviderFromEnv,
		RunDemo:         demoruns.Run,
	}
}

func runCLI(args []string, deps cliDeps) int {
	if deps.Stdout == nil {
		deps.Stdout = io.Discard
	}
	if deps.Stderr == nil {
		deps.Stderr = io.Discard
	}
	if deps.HasDemo == nil {
		deps.HasDemo = func(string) bool { return false }
	}
	if deps.DemoNames == nil {
		deps.DemoNames = func() []string { return nil }
	}
	if deps.ProviderFromEnv == nil || deps.RunDemo == nil {
		fmt.Fprintln(deps.Stderr, "xagent: cli dependencies are incomplete")
		return 1
	}

	if len(args) < 1 {
		usage(deps.Stderr)
		return 2
	}
	first := args[0]
	switch first {
	case "version":
		fmt.Fprintln(deps.Stdout, "xagent 0.1.0")
		return 0
	case "demo":
		return demoCmd(context.Background(), args[1:], deps)
	default:
		if deps.HasDemo(first) {
			return demoCmd(context.Background(), args, deps)
		}
		usage(deps.Stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "用法：xagent <version|demo|[示例名]> [参数]\n")
	fmt.Fprintf(w, "  demo [名称] [-model M] [-v]  — 运行内置示例（默认名称：starter）\n")
	fmt.Fprintf(w, "  或直接：xagent starter（示例名等价于 demo <名称>）\n")
	fmt.Fprintf(w, "    -stream=true|false  — 模型文本流式输出到 stdout（默认 true）\n")
	fmt.Fprintf(w, "    需要环境变量 XAI_API_KEY；可选用 OPENAI_BASE_URL\n")
}

func demoCmd(ctx context.Context, args []string, deps cliDeps) int {
	name, flagArgs := splitDemoArgs(args)
	if name == "" {
		name = "starter"
	}

	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(deps.Stderr)
	model := fs.String("model", defaultDemoModel, "聊天模型 ID")
	verbose := fs.Bool("v", false, "输出详细的 crew 日志")
	stream := fs.Bool("stream", true, "模型输出流式打印到 stdout（false 则为整块输出）")
	if err := fs.Parse(flagArgs); err != nil {
		return 1
	}

	if !deps.HasDemo(name) {
		fmt.Fprintf(deps.Stderr, "未知示例 %q\n", name)
		fmt.Fprintln(deps.Stderr, "可用示例：")
		for _, n := range deps.DemoNames() {
			fmt.Fprintf(deps.Stderr, "  %s\n", n)
		}
		return 2
	}

	p, err := deps.ProviderFromEnv(ctx)
	if err != nil {
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}
	if err := deps.RunDemo(ctx, p, name, demoruns.Options{
		Model:   xai.Model(*model),
		Verbose: *verbose,
		Stream:  *stream,
	}); err != nil {
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}
	return 0
}

// splitDemoArgs 返回示例名称（可选的首个非 flag 参数）以及供 flag 解析的剩余参数。
func splitDemoArgs(args []string) (name string, flagArgs []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}
