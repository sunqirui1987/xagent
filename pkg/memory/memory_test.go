package memory_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/memory"
)

func TestInMemory_PutGet(t *testing.T) {
	t.Parallel()
	s := memory.NewInMemory()
	ctx := context.Background()
	if err := s.Put(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	got, ok := s.Get(ctx, "k")
	if !ok || got != "v" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	_, ok = s.Get(ctx, "missing")
	if ok {
		t.Fatal("expected miss")
	}
}

func TestFileJSON_PutGetRoundtripNewFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "mem.json")
	ctx := context.Background()

	s, err := memory.OpenFileJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	s2, err := memory.OpenFileJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := s2.Get(ctx, "k")
	if !ok || got != "v" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestFileJSON_PutReturnsErrorWhenParentMissing(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "missing", "mem.json")
	ctx := context.Background()

	s, err := memory.OpenFileJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	err = s.Put(ctx, "k", "v")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("err=%v", err)
	}
}
