package events

import (
	"context"
	"encoding/json"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

// LLM event names for Bus subscribers (fine-grained model/tool loop).
const (
	EventLLMRequestStart   = "llm.request_start"
	EventLLMAssistantText  = "llm.assistant_text"
	EventLLMTextDelta      = "llm.text_delta"
	EventLLMToolStart      = "llm.tool_start"
	EventLLMToolEnd        = "llm.tool_end"
	EventLLMGenError       = "llm.gen_error"
	EventLLMAssistantFinal = "llm.assistant_final"
	EventLLMStepError      = "llm.step_error"
)

// LLMCallbacksForBus returns hooks that forward RunToolLoop activity to b.
func LLMCallbacksForBus(b *Bus) *llm.LoopCallbacks {
	if b == nil {
		return nil
	}
	return &llm.LoopCallbacks{
		LLMRequestStart: func(ctx context.Context, round int, agent string) {
			b.Emit(ctx, Event{Name: EventLLMRequestStart, Data: map[string]any{"round": round, "agent": agent}})
		},
		AssistantText: func(ctx context.Context, round int, agent, text string) {
			b.Emit(ctx, Event{Name: EventLLMAssistantText, Data: map[string]any{"round": round, "agent": agent, "text": text}})
		},
		TextDelta: func(ctx context.Context, round int, agent, delta string) {
			b.Emit(ctx, Event{Name: EventLLMTextDelta, Data: map[string]any{"round": round, "agent": agent, "delta": delta}})
		},
		ToolCallStart: func(ctx context.Context, round int, agent string, call xai.ToolUse) {
			in, _ := toolUseInputRaw(call.Input)
			b.Emit(ctx, Event{Name: EventLLMToolStart, Data: map[string]any{
				"round": round, "agent": agent, "id": call.ID, "name": call.Name, "arguments_json": in,
			}})
		},
		ToolCallEnd: func(ctx context.Context, round int, agent string, call xai.ToolUse, result json.RawMessage, runErr error) {
			payload := map[string]any{
				"round": round, "agent": agent, "id": call.ID, "name": call.Name, "result_json": json.RawMessage(result),
			}
			if runErr != nil {
				payload["handler_error"] = runErr.Error()
			}
			b.Emit(ctx, Event{Name: EventLLMToolEnd, Data: payload})
		},
		LLMGenError: func(ctx context.Context, round int, agent string, err error) {
			b.Emit(ctx, Event{Name: EventLLMGenError, Data: map[string]any{"round": round, "agent": agent, "error": err.Error()}})
		},
		AssistantFinal: func(ctx context.Context, agent, text string) {
			b.Emit(ctx, Event{Name: EventLLMAssistantFinal, Data: map[string]any{"agent": agent, "text": text}})
		},
		StepError: func(ctx context.Context, err error) {
			b.Emit(ctx, Event{Name: EventLLMStepError, Data: map[string]any{"error": err.Error()}})
		},
	}
}

func toolUseInputRaw(v any) (json.RawMessage, error) {
	switch x := v.(type) {
	case json.RawMessage:
		return x, nil
	case []byte:
		return json.RawMessage(x), nil
	case string:
		return json.RawMessage(x), nil
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(b), nil
	}
}
