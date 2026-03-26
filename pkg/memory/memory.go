// Package memory provides pluggable short-term context between tasks.
package memory

import (
	"context"
	"sync"
)

// Store remembers key-value snippets scoped to an xagent Kickoff run.
type Store interface {
	Put(ctx context.Context, key, value string) error
	Get(ctx context.Context, key string) (string, bool)
}

// InMemory is a goroutine-safe in-memory Store.
type InMemory struct {
	mu sync.RWMutex
	m  map[string]string
}

// NewInMemory returns an empty store.
func NewInMemory() *InMemory {
	return &InMemory{m: make(map[string]string)}
}

// Put implements Store.
func (s *InMemory) Put(ctx context.Context, key, value string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
	return nil
}

// Get implements Store.
func (s *InMemory) Get(ctx context.Context, key string) (string, bool) {
	_ = ctx
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok
}
