package events_test

import (
	"context"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/events"
)

func TestBus_OnEmit(t *testing.T) {
	t.Parallel()
	b := events.NewBus()
	var got string
	b.On("e1", func(ctx context.Context, e events.Event) {
		if s, ok := e.Data.(string); ok {
			got = s
		}
	})
	b.Emit(context.Background(), events.Event{Name: "e1", Data: "x"})
	if got != "x" {
		t.Fatalf("got %q", got)
	}
}
