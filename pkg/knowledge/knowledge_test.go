package knowledge_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/knowledge"
)

func TestMemoryRetriever_Retrieve(t *testing.T) {
	t.Parallel()
	r := &knowledge.MemoryRetriever{
		GetAll: func(ctx context.Context) map[string]string {
			return map[string]string{"a": "hello"}
		},
	}
	ch, err := r.Retrieve(context.Background(), "q", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 1 || ch[0].Content != "hello" {
		t.Fatalf("%+v", ch)
	}
}

func TestTextFileRetriever_wholeFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(p, []byte("  hello world  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &knowledge.TextFileRetriever{Path: p}
	ch, err := r.Retrieve(context.Background(), "q", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 1 || ch[0].Content != "hello world" || ch[0].Source != p {
		t.Fatalf("%+v", ch)
	}
}

func TestTextFileRetriever_splitSeparator(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(p, []byte("a||b||c"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &knowledge.TextFileRetriever{Path: p, Separator: "||"}
	ch, err := r.Retrieve(context.Background(), "q", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch) != 2 || ch[0].Content != "a" || ch[1].Content != "b" {
		t.Fatalf("%+v", ch)
	}
}

func TestVectorRetriever_topMatch(t *testing.T) {
	t.Parallel()
	chunks := []knowledge.Chunk{
		{Content: "apple pie", Source: "1"},
		{Content: "banana bread", Source: "2"},
		{Content: "apple crisp", Source: "3"},
	}
	// fixed “embedding”: word hits on "apple" dimension 0, "banana" on dimension 1
	vecs := [][]float64{
		{1, 0},
		{0, 1},
		{1, 0},
	}
	embed := func(ctx context.Context, text string) ([]float64, error) {
		_ = ctx
		v := []float64{0, 0}
		if strings.Contains(strings.ToLower(text), "apple") {
			v[0] = 1
		}
		if strings.Contains(strings.ToLower(text), "banana") {
			v[1] = 1
		}
		return v, nil
	}
	r := &knowledge.VectorRetriever{Chunks: chunks, Vectors: vecs, Embed: embed}
	out, err := r.Retrieve(context.Background(), "recipes with apple", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 {
		t.Fatalf("%+v", out)
	}
	if out[2].Content != "banana bread" {
		t.Fatalf("expected lowest similarity last, got %+v", out)
	}
}
