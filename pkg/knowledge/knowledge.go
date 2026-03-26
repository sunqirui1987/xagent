// Package knowledge holds retrievable context for agents (minimal interface).
package knowledge

import "context"

// Chunk is a slice of text returned for agent context.
type Chunk struct {
	Content string
	Source  string
}

// Retriever fetches relevant chunks for a query (vector DB or RAG can implement this).
type Retriever interface {
	Retrieve(ctx context.Context, query string, limit int) ([]Chunk, error)
}

// MemoryRetriever adapts pkg/memory.Store entries into chunks (demo / simple RAG stand-in).
type MemoryRetriever struct {
	GetAll func(ctx context.Context) map[string]string
}

// Retrieve implements Retriever.
func (m *MemoryRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Chunk, error) {
	_ = query
	if m == nil || m.GetAll == nil {
		return nil, nil
	}
	all := m.GetAll(ctx)
	var out []Chunk
	for k, v := range all {
		out = append(out, Chunk{Content: v, Source: k})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}
