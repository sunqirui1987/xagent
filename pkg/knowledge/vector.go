package knowledge

import (
	"context"
	"fmt"
	"math"
	"sort"
)

// VectorRetriever ranks Chunks by cosine similarity between Embed(query) and precomputed Vectors.
// Len(Chunks) must equal len(Vectors); each vector must have the same dimension as embeddings returned for the query.
type VectorRetriever struct {
	Chunks  []Chunk
	Vectors [][]float64
	Embed   func(ctx context.Context, text string) ([]float64, error)
}

// Retrieve implements Retriever.
func (v *VectorRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Chunk, error) {
	if v == nil || v.Embed == nil {
		return nil, fmt.Errorf("knowledge: VectorRetriever.Embed is required")
	}
	if len(v.Chunks) != len(v.Vectors) {
		return nil, fmt.Errorf("knowledge: len(Chunks)=%d len(Vectors)=%d", len(v.Chunks), len(v.Vectors))
	}
	q, err := v.Embed(ctx, query)
	if err != nil {
		return nil, err
	}
	type scored struct {
		i int
		s float64
	}
	ss := make([]scored, 0, len(v.Chunks))
	for i := range v.Chunks {
		ss = append(ss, scored{i: i, s: cosineSimilarity(q, v.Vectors[i])})
	}
	sort.Slice(ss, func(a, b int) bool { return ss[a].s > ss[b].s })
	if limit <= 0 || limit > len(ss) {
		limit = len(ss)
	}
	out := make([]Chunk, 0, limit)
	for j := 0; j < limit && j < len(ss); j++ {
		out = append(out, v.Chunks[ss[j].i])
	}
	return out, nil
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
