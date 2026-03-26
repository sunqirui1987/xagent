package main

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/cmd/xagent/internal/demoruns"
	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestRunCLI_NoArgsShowsUsage(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := runCLI(nil, cliDeps{
		Stdout:          &stdout,
		Stderr:          &stderr,
		ProviderFromEnv: func(context.Context) (llm.Provider, error) { return nil, nil },
		RunDemo:         func(context.Context, llm.Provider, string, demoruns.Options) error { return nil },
	})
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), "用法：xagent") {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestRunCLI_Version(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"version"}, cliDeps{
		Stdout:          &stdout,
		Stderr:          &stderr,
		ProviderFromEnv: func(context.Context) (llm.Provider, error) { return nil, nil },
		RunDemo:         func(context.Context, llm.Provider, string, demoruns.Options) error { return nil },
	})
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	if strings.TrimSpace(stdout.String()) != "xagent 0.1.0" {
		t.Fatalf("stdout=%q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestRunCLI_UnknownCommand(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"missing"}, cliDeps{
		Stdout:          &stdout,
		Stderr:          &stderr,
		HasDemo:         func(string) bool { return false },
		ProviderFromEnv: func(context.Context) (llm.Provider, error) { return nil, nil },
		RunDemo:         func(context.Context, llm.Provider, string, demoruns.Options) error { return nil },
	})
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), "用法：xagent") {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestRunCLI_UnknownDemoListsRegisteredNames(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"demo", "missing"}, cliDeps{
		Stdout:          &stdout,
		Stderr:          &stderr,
		HasDemo:         func(string) bool { return false },
		DemoNames:       func() []string { return []string{"starter", "hierarchical_lead"} },
		ProviderFromEnv: func(context.Context) (llm.Provider, error) { return nil, nil },
		RunDemo:         func(context.Context, llm.Provider, string, demoruns.Options) error { return nil },
	})
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), `未知示例 "missing"`) {
		t.Fatalf("stderr=%q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "starter") || !strings.Contains(stderr.String(), "hierarchical_lead") {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestRunCLI_DemoAliasParsesFlagsAndRunsDemo(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	var gotName string
	var gotOpt demoruns.Options
	providerCalls := 0
	code := runCLI([]string{"starter", "-model", "demo-model", "-v", "-stream=false"}, cliDeps{
		Stdout:    &stdout,
		Stderr:    &stderr,
		HasDemo:   func(name string) bool { return name == "starter" },
		DemoNames: func() []string { return []string{"starter"} },
		ProviderFromEnv: func(context.Context) (llm.Provider, error) {
			providerCalls++
			return nil, nil
		},
		RunDemo: func(ctx context.Context, p llm.Provider, name string, opt demoruns.Options) error {
			_ = ctx
			_ = p
			gotName = name
			gotOpt = opt
			return nil
		},
	})
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	if providerCalls != 1 {
		t.Fatalf("providerCalls=%d", providerCalls)
	}
	if gotName != "starter" {
		t.Fatalf("gotName=%q", gotName)
	}
	wantOpt := demoruns.Options{Model: xai.Model("demo-model"), Verbose: true, Stream: false}
	if !reflect.DeepEqual(gotOpt, wantOpt) {
		t.Fatalf("gotOpt=%+v want=%+v", gotOpt, wantOpt)
	}
}

func TestRunCLI_DemoProviderError(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"demo", "starter"}, cliDeps{
		Stdout:    &stdout,
		Stderr:    &stderr,
		HasDemo:   func(name string) bool { return name == "starter" },
		DemoNames: func() []string { return []string{"starter"} },
		ProviderFromEnv: func(context.Context) (llm.Provider, error) {
			return nil, errors.New("missing key")
		},
		RunDemo: func(context.Context, llm.Provider, string, demoruns.Options) error { return nil },
	})
	if code != 1 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), "missing key") {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestSplitDemoArgs(t *testing.T) {
	t.Parallel()
	name, flags := splitDemoArgs([]string{"starter", "-v"})
	if name != "starter" {
		t.Fatalf("name=%q", name)
	}
	if !reflect.DeepEqual(flags, []string{"-v"}) {
		t.Fatalf("flags=%v", flags)
	}

	name, flags = splitDemoArgs([]string{"-v"})
	if name != "" {
		t.Fatalf("name=%q", name)
	}
	if !reflect.DeepEqual(flags, []string{"-v"}) {
		t.Fatalf("flags=%v", flags)
	}
}
