// Package events is a minimal pub/sub bus for orchestration hooks.
package events

import (
	"context"
	"sync"
)

// Event is a named payload.
type Event struct {
	Name string
	Data any
}

// Handler receives events.
type Handler func(ctx context.Context, e Event)

// Bus dispatches events to subscribers.
type Bus struct {
	mu   sync.RWMutex
	subs map[string][]Handler
	all  []Handler
}

// NewBus returns an empty Bus.
func NewBus() *Bus {
	return &Bus{subs: make(map[string][]Handler)}
}

// On registers h for a specific event name.
func (b *Bus) On(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[name] = append(b.subs[name], h)
}

// OnAny registers h for every event.
func (b *Bus) OnAny(h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.all = append(b.all, h)
}

// Emit invokes matching handlers.
func (b *Bus) Emit(ctx context.Context, e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, h := range b.all {
		h(ctx, e)
	}
	for _, h := range b.subs[e.Name] {
		h(ctx, e)
	}
}
