package flow_test

import (
	"context"
	"sync"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/events"
	"github.com/sunqirui1987/xagent/pkg/flow"
)

func TestFlow_BusEvents(t *testing.T) {
	t.Parallel()
	bus := events.NewBus()
	var names []string
	var mu sync.Mutex
	bus.OnAny(func(ctx context.Context, e events.Event) {
		mu.Lock()
		names = append(names, e.Name)
		mu.Unlock()
	})
	f := &flow.Flow{
		Name: "test",
		Bus:  bus,
		Steps: []flow.Step{
			func(ctx context.Context, fc *flow.Context) error { return nil },
		},
	}
	if err := f.Run(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(names) < 4 {
		t.Fatalf("events: %v", names)
	}
	if names[0] != "flow.start" || names[len(names)-1] != "flow.end" {
		t.Fatalf("order: %v", names)
	}
}
