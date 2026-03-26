package llm

import (
	"context"
	"encoding/json"

	xai "github.com/goplus/xai/spec"
)

// LoopCallbacks receives optional hooks for a tool loop (RunToolLoop). Nil fields are ignored.
// agentDisplayName comes from LoopConfig.AgentDisplayName when set (e.g. crew Agent Role).
type LoopCallbacks struct {
	LLMRequestStart func(ctx context.Context, round int, agentDisplayName string)

	AssistantText func(ctx context.Context, round int, agentDisplayName string, text string)

	TextDelta func(ctx context.Context, round int, agentDisplayName string, delta string)

	ToolCallStart func(ctx context.Context, round int, agentDisplayName string, call xai.ToolUse)

	ToolCallEnd func(ctx context.Context, round int, agentDisplayName string, call xai.ToolUse, result json.RawMessage, runErr error)

	LLMGenError func(ctx context.Context, round int, agentDisplayName string, err error)

	AssistantFinal func(ctx context.Context, agentDisplayName string, text string)

	StepError func(ctx context.Context, err error)
}

func (c *LoopCallbacks) onLLMRequestStart(ctx context.Context, round int, agent string) {
	if c == nil || c.LLMRequestStart == nil {
		return
	}
	c.LLMRequestStart(ctx, round, agent)
}

func (c *LoopCallbacks) onAssistantText(ctx context.Context, round int, agent, text string) {
	if c == nil || c.AssistantText == nil {
		return
	}
	c.AssistantText(ctx, round, agent, text)
}

func (c *LoopCallbacks) onTextDelta(ctx context.Context, round int, agent, delta string) {
	if c == nil || c.TextDelta == nil {
		return
	}
	c.TextDelta(ctx, round, agent, delta)
}

func (c *LoopCallbacks) onToolCallStart(ctx context.Context, round int, agent string, call xai.ToolUse) {
	if c == nil || c.ToolCallStart == nil {
		return
	}
	c.ToolCallStart(ctx, round, agent, call)
}

func (c *LoopCallbacks) onToolCallEnd(ctx context.Context, round int, agent string, call xai.ToolUse, result json.RawMessage, runErr error) {
	if c == nil || c.ToolCallEnd == nil {
		return
	}
	c.ToolCallEnd(ctx, round, agent, call, result, runErr)
}

func (c *LoopCallbacks) onLLMGenError(ctx context.Context, round int, agent string, err error) {
	if c == nil || c.LLMGenError == nil {
		return
	}
	c.LLMGenError(ctx, round, agent, err)
}

func (c *LoopCallbacks) onAssistantFinal(ctx context.Context, agent, text string) {
	if c == nil || c.AssistantFinal == nil {
		return
	}
	c.AssistantFinal(ctx, agent, text)
}

func (c *LoopCallbacks) onStepError(ctx context.Context, err error) {
	if c == nil || c.StepError == nil {
		return
	}
	c.StepError(ctx, err)
}
