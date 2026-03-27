// Package llm bridges xagent orchestration to github.com/goplus/xai providers.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strings"

	xai "github.com/goplus/xai/spec"
)

// Provider is the subset of xai.Service required for agent tool loops.
// Typically a *openai.Service from github.com/goplus/xai/spec/openai.
type Provider interface {
	Features() xai.Feature
	Gen(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) (xai.GenResponse, error)
	GenStream(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) iter.Seq2[xai.GenResponse, error]
	Params() xai.ParamBuilder
	Options() xai.OptionBuilder
	Images() xai.ImageBuilder
	Docs() xai.DocumentBuilder
	UserMsg() xai.MsgBuilder
	AssistantMsg() xai.MsgBuilder
	ToolDef(name string) xai.Tool
	Tool(name string) xai.Tool
	// Texts builds a TextBuilder for System() / ParamBuilder (must be the provider-native implementation, e.g. openai.Service.Texts).
	Texts(texts ...string) xai.TextBuilder
}

// ToolHandler runs a tool by name with JSON arguments from the model.
type ToolHandler func(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error)

// LoopConfig controls a multi-turn tool loop for an agent step.
type LoopConfig struct {
	Model           xai.Model
	System          string
	MaxToolRounds   int
	Temperature     float64
	HasTemperature  bool
	MaxOutputTokens int64
	Callbacks       *LoopCallbacks
	// Stream uses Provider.GenStream for each generation when true (incremental text via LoopCallbacks.TextDelta).
	// Streaming tool-call aggregation is supported for OpenAI Chat Completions (v1) via goplus/xai.
	Stream bool
	// AgentDisplayName is optional UI/log label for this loop (e.g. Chinese Role from crew.Agent).
	AgentDisplayName string
}

// ValidateProviderCapabilities rejects providers that cannot satisfy the configured loop mode.
func ValidateProviderCapabilities(p Provider, cfg LoopConfig) error {
	if p == nil {
		return errors.New("llm: provider is nil")
	}
	features := p.Features()
	if features&xai.FeatureGen == 0 {
		return errors.New("llm: provider does not support Gen")
	}
	if cfg.Stream && features&xai.FeatureGenStream == 0 {
		return errors.New("llm: provider does not support GenStream")
	}
	return nil
}

// chatParams builds xai.ParamBuilder for one generation (shared by Gen and GenStream).
func chatParams(p Provider, cfg LoopConfig, msgs []xai.MsgBuilder, toolNames []string) xai.ParamBuilder {
	params := p.Params().Model(cfg.Model).Messages(msgs...)
	if cfg.System != "" {
		params = params.System(p.Texts(cfg.System))
	}
	if cfg.MaxOutputTokens > 0 {
		params = params.MaxOutputTokens(cfg.MaxOutputTokens)
	}
	if cfg.HasTemperature {
		params = params.Temperature(cfg.Temperature)
	}
	var toolRefs []xai.ToolBase
	for _, n := range toolNames {
		toolRefs = append(toolRefs, p.Tool(n))
	}
	if len(toolRefs) > 0 {
		params = params.Tools(toolRefs...)
	}
	return params
}

// RunToolLoop calls the model, executes tool_use parts via handler, feeds tool_result back, until the model returns text only or MaxToolRounds is hit.
func RunToolLoop(ctx context.Context, p Provider, cfg LoopConfig, history []xai.MsgBuilder, toolNames []string, handler ToolHandler) (assistantText string, err error) {
	if cfg.MaxToolRounds <= 0 {
		cfg.MaxToolRounds = 15
	}
	msgs := append([]xai.MsgBuilder(nil), history...)
	toolRound := 0
	genIdx := 0
	cb := cfg.Callbacks
	agentLabel := cfg.AgentDisplayName
	for {
		err = nil
		params := chatParams(p, cfg, msgs, toolNames)
		if cb != nil {
			cb.onLLMRequestStart(ctx, genIdx, agentLabel)
		}

		var text string
		var toolUses []xai.ToolUse
		var assistantMsg xai.MsgBuilder

		if cfg.Stream {
			var combinedText strings.Builder
			var finalResp xai.GenResponse
			for resp, serr := range p.GenStream(ctx, params, p.Options()) {
				if serr != nil {
					err = serr
					break
				}
				if resp == nil || resp.Len() == 0 {
					continue
				}
				if xai.IsStreamTextDelta(resp) {
					cand := resp.At(0)
					var delta string
					for i := 0; i < cand.Parts(); i++ {
						delta += cand.Part(i).Text()
					}
					if delta != "" {
						combinedText.WriteString(delta)
						if cb != nil {
							cb.onTextDelta(ctx, genIdx, agentLabel, delta)
						}
					}
					continue
				}
				finalResp = resp
			}
			if err != nil {
				if cb != nil {
					cb.onLLMGenError(ctx, genIdx, agentLabel, err)
					cb.onStepError(ctx, err)
				}
				return "", err
			}
			if finalResp != nil && finalResp.Len() > 0 {
				cand := finalResp.At(0)
				for i := 0; i < cand.Parts(); i++ {
					part := cand.Part(i)
					if tu, ok := part.AsToolUse(); ok {
						toolUses = append(toolUses, tu)
						continue
					}
					text += part.Text()
				}
				assistantMsg = cand.ToMsg()
			} else {
				text = combinedText.String()
				assistantMsg = p.AssistantMsg().Text(text)
			}
		} else {
			resp, gerr := p.Gen(ctx, params, p.Options())
			if gerr != nil {
				if cb != nil {
					cb.onLLMGenError(ctx, genIdx, agentLabel, gerr)
					cb.onStepError(ctx, gerr)
				}
				return "", gerr
			}
			if resp.Len() == 0 {
				if cb != nil {
					cb.onAssistantFinal(ctx, agentLabel, "")
				}
				return "", nil
			}
			cand := resp.At(0)
			for i := 0; i < cand.Parts(); i++ {
				part := cand.Part(i)
				if tu, ok := part.AsToolUse(); ok {
					toolUses = append(toolUses, tu)
					continue
				}
				text += part.Text()
			}
			assistantMsg = cand.ToMsg()
		}

		if cb != nil {
			cb.onAssistantText(ctx, genIdx, agentLabel, text)
		}
		if len(toolUses) == 0 {
			if cb != nil {
				cb.onAssistantFinal(ctx, agentLabel, text)
			}
			return text, nil
		}
		toolRound++
		if toolRound > cfg.MaxToolRounds {
			err = ErrMaxToolRounds
			if cb != nil {
				cb.onStepError(ctx, err)
			}
			return "", err
		}
		msgs = append(msgs, assistantMsg)
		for _, tu := range toolUses {
			if cb != nil {
				cb.onToolCallStart(ctx, genIdx, agentLabel, tu)
			}
			var raw json.RawMessage
			var aerr error
			if handler != nil {
				in, _ := toolInputJSON(tu.Input)
				raw, aerr = handler(ctx, tu.Name, in)
				if aerr != nil {
					errMsg, merr := json.Marshal(map[string]string{"error": aerr.Error()})
					if merr != nil {
						raw = json.RawMessage(`{"error":"marshal failed"}`)
					} else {
						raw = errMsg
					}
				}
			} else {
				raw = json.RawMessage(`{"error":"no tool handler"}`)
			}
			if cb != nil {
				cb.onToolCallEnd(ctx, genIdx, agentLabel, tu, raw, aerr)
			}
			msgs = append(msgs, p.UserMsg().ToolResult(xai.ToolResult{
				ID:     tu.ID,
				Name:   tu.Name,
				Result: raw,
			}))
		}
		genIdx++
	}
}

// ErrMaxToolRounds is returned when the tool loop exceeds LoopConfig.MaxToolRounds.
var ErrMaxToolRounds = errors.New("llm: max tool rounds exceeded")

func toolInputJSON(v any) (json.RawMessage, error) {
	switch x := v.(type) {
	case json.RawMessage:
		return x, nil
	case []byte:
		return json.RawMessage(x), nil
	case string:
		return json.RawMessage(x), nil
	default:
		return json.Marshal(v)
	}
}
