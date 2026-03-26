package builtin_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/tools/builtin"
)

func TestReadWriteFileTool(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "sub", "a.txt")
	w := builtin.WriteFileTool()
	ctx := context.Background()
	raw, err := w.Run(ctx, json.RawMessage(`{"path":`+jsonMarshal(t, p)+`,"content":"hi"}`))
	if err != nil {
		t.Fatal(err)
	}
	var wout map[string]any
	if err := json.Unmarshal(raw, &wout); err != nil {
		t.Fatal(err)
	}
	if wout["ok"] != true {
		t.Fatalf("write: %s", raw)
	}
	r := builtin.ReadFileTool()
	raw, err = r.Run(ctx, json.RawMessage(`{"path":`+jsonMarshal(t, p)+`}`))
	if err != nil {
		t.Fatal(err)
	}
	var rout map[string]string
	if err := json.Unmarshal(raw, &rout); err != nil {
		t.Fatal(err)
	}
	if rout["content"] != "hi" {
		t.Fatalf("read: %q", rout["content"])
	}
}

func jsonMarshal(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadFileTool_error(t *testing.T) {
	t.Parallel()
	r := builtin.ReadFileTool()
	ctx := context.Background()
	raw, err := r.Run(ctx, json.RawMessage(`{"path":`+jsonMarshal(t, filepath.Join(t.TempDir(), "nope"))+`}`))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Fatal(raw)
	}
	var m map[string]string
	_ = json.Unmarshal(raw, &m)
	if m["error"] == "" {
		t.Fatalf("expected error key: %s", raw)
	}
}
