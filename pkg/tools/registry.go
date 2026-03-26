// Package tools registers executable tools on an llm.Provider (xai ToolDef).
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

// Tool is a name, description, optional JSON Schema for arguments, and a Run handler.
type Tool struct {
	Name        string
	Description string
	// Parameters is a JSON object (OpenAPI-style) for the function arguments:
	// typically {"type":"object","properties":{...},"required":[...]}.
	// Empty means the provider default (minimal object schema).
	Parameters json.RawMessage
	Run        func(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
}

// Register defines tools on the provider and returns their names plus a combined handler for llm.RunToolLoop.
// If schemaSeen is non-nil, names already present in the map are updated with p.Tool(name).Description(...)
// instead of ToolDef, so the same llm.Provider can be reused across multiple registration rounds (e.g. per-task crew steps).
// The map is updated for every newly ToolDef'd name. Pass nil to always use ToolDef (single-shot registration).
func Register(p llm.Provider, defs []Tool, schemaSeen map[string]struct{}) (names []string, handler llm.ToolHandler, err error) {
	byName := make(map[string]Tool, len(defs))
	for _, t := range defs {
		if t.Name == "" {
			return nil, nil, fmt.Errorf("tools: empty tool name")
		}
		if _, dup := byName[t.Name]; dup {
			return nil, nil, fmt.Errorf("tools: duplicate tool %q", t.Name)
		}
		if schemaSeen != nil {
			if _, ok := schemaSeen[t.Name]; ok {
				ref := p.Tool(t.Name).Description(t.Description)
				toolAssignParameters(ref, t.Parameters)
			} else {
				applyToolDef(p, t.Name, t.Description, t.Parameters)
				schemaSeen[t.Name] = struct{}{}
			}
		} else {
			applyToolDef(p, t.Name, t.Description, t.Parameters)
		}
		byName[t.Name] = t
		names = append(names, t.Name)
	}
	handler = func(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
		t, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("unknown tool %q", name)
		}
		if t.Run == nil {
			return json.RawMessage(`{"error":"tool has no Run"}`), nil
		}
		return t.Run(ctx, args)
	}
	return names, handler, nil
}

func applyToolDef(p llm.Provider, name, description string, parameters json.RawMessage) {
	ref := p.ToolDef(name).Description(description)
	toolAssignParameters(ref, parameters)
}

// toolAssignParameters sets the argument schema on a tool reference. It uses a
// type assertion because xai.Tool in some spec versions does not list Parameters,
// even though concrete providers (e.g. openai.Service) implement it.
func toolAssignParameters(ref xai.Tool, schema json.RawMessage) {
	if len(schema) == 0 {
		return
	}
	type withParams interface {
		Parameters(json.RawMessage) xai.Tool
	}
	if w, ok := ref.(withParams); ok {
		w.Parameters(schema)
	}
}
