package knowledge

import (
	"context"
	"os"
	"strings"
)

// TextFileRetriever reads a UTF-8 text file and exposes it as Retrieve chunks.
// Separator splits the file into multiple chunks; if empty, the whole file is one chunk (after TrimSpace).
type TextFileRetriever struct {
	Path      string
	Separator string
}

// Retrieve implements Retriever. The query argument is ignored.
func (t *TextFileRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Chunk, error) {
	_ = query
	_ = ctx
	if t == nil || t.Path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(t.Path)
	if err != nil {
		return nil, err
	}
	content := string(b)
	sep := t.Separator
	if sep == "" {
		s := strings.TrimSpace(content)
		if s == "" {
			return nil, nil
		}
		return []Chunk{{Content: s, Source: t.Path}}, nil
	}
	var out []Chunk
	for _, p := range strings.Split(content, sep) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, Chunk{Content: p, Source: t.Path})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}
