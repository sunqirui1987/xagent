package flow_test

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/flow"
)

func TestFlow_Run(t *testing.T) {
	t.Parallel()
	var steps int
	f := &flow.Flow{
		Name: "t",
		Steps: []flow.Step{
			func(ctx context.Context, fc *flow.Context) error {
				steps++
				fc.Data["k"] = "v"
				return nil
			},
		},
	}
	fc := &flow.Context{Data: map[string]any{}}
	if err := f.Run(context.Background(), fc); err != nil {
		t.Fatal(err)
	}
	if steps != 1 {
		t.Fatalf("steps=%d", steps)
	}
	if fc.Data["k"] != "v" {
		t.Fatalf("data=%v", fc.Data)
	}
}

func TestStepIf_thenBranch(t *testing.T) {
	t.Parallel()
	var ranThen, ranElse bool
	st := flow.StepIf(
		func(fc *flow.Context) bool { return fc.Data["pick"].(bool) },
		func(ctx context.Context, fc *flow.Context) error {
			ranThen = true
			return nil
		},
		func(ctx context.Context, fc *flow.Context) error {
			ranElse = true
			return nil
		},
	)
	fc := &flow.Context{Data: map[string]any{"pick": true}}
	if err := st(context.Background(), fc); err != nil {
		t.Fatal(err)
	}
	if !ranThen || ranElse {
		t.Fatalf("then=%v else=%v", ranThen, ranElse)
	}
}

func TestStepIf_elseBranch(t *testing.T) {
	t.Parallel()
	var ranThen, ranElse bool
	st := flow.StepIf(
		func(fc *flow.Context) bool { return fc.Data["pick"].(bool) },
		func(ctx context.Context, fc *flow.Context) error {
			ranThen = true
			return nil
		},
		func(ctx context.Context, fc *flow.Context) error {
			ranElse = true
			return nil
		},
	)
	fc := &flow.Context{Data: map[string]any{"pick": false}}
	if err := st(context.Background(), fc); err != nil {
		t.Fatal(err)
	}
	if ranThen || !ranElse {
		t.Fatalf("then=%v else=%v", ranThen, ranElse)
	}
}

func TestStepCheckpoint(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "cp.json")
	f := &flow.Flow{
		Steps: []flow.Step{
			func(ctx context.Context, fc *flow.Context) error {
				fc.Data["a"] = 1
				return nil
			},
			flow.StepCheckpoint(path),
		},
	}
	fc := &flow.Context{Data: map[string]any{}}
	if err := f.Run(context.Background(), fc); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(b)
	if !strings.Contains(body, `"a"`) || !strings.Contains(body, `1`) {
		t.Fatalf("checkpoint: %s", b)
	}
}

func TestStepHumanInput(t *testing.T) {
	t.Parallel()
	rd := bufio.NewReader(strings.NewReader("  hello world  \n"))
	st := flow.StepHumanInput("answer", func() (string, error) {
		return rd.ReadString('\n')
	})
	fc := &flow.Context{Data: map[string]any{}}
	if err := st(context.Background(), fc); err != nil {
		t.Fatal(err)
	}
	if fc.Data["answer"] != "hello world" {
		t.Fatalf("%q", fc.Data["answer"])
	}
}
