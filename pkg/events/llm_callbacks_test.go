package events_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/events"
)

func TestLLMCallbacksForBus_emits(t *testing.T) {
	b := events.NewBus()
	var names []string
	b.OnAny(func(ctx context.Context, e events.Event) {
		names = append(names, e.Name)
	})
	cb := events.LLMCallbacksForBus(b)
	ctx := context.Background()
	cb.LLMRequestStart(ctx, 0, "测试员")
	cb.AssistantText(ctx, 0, "测试员", "hi")
	cb.ToolCallStart(ctx, 0, "测试员", xai.ToolUse{ID: "1", Name: "t", Input: json.RawMessage(`{}`)})
	cb.ToolCallEnd(ctx, 0, "测试员", xai.ToolUse{ID: "1", Name: "t"}, json.RawMessage(`{}`), nil)
	cb.AssistantFinal(ctx, "测试员", "done")

	want := []string{
		events.EventLLMRequestStart,
		events.EventLLMAssistantText,
		events.EventLLMToolStart,
		events.EventLLMToolEnd,
		events.EventLLMAssistantFinal,
	}
	if len(names) != len(want) {
		t.Fatalf("got %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("idx %d: got %q want %q", i, names[i], want[i])
		}
	}
}

func TestLLMCallbacksForBus_nilBus(t *testing.T) {
	if events.LLMCallbacksForBus(nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestLLMCallbacksForBus_genError(t *testing.T) {
	b := events.NewBus()
	var got string
	b.On(events.EventLLMGenError, func(ctx context.Context, e events.Event) {
		m := e.Data.(map[string]any)
		got = m["error"].(string)
	})
	cb := events.LLMCallbacksForBus(b)
	cb.LLMGenError(context.Background(), 0, "", errSentinel{})
	if !strings.Contains(got, "sentinel") {
		t.Fatalf("got %q", got)
	}
}

type errSentinel struct{}

func (errSentinel) Error() string { return "sentinel" }
