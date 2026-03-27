package tools_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

func TestRegister_DuplicateName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	defs := []tools.Tool{
		{Name: "a", Description: "one"},
		{Name: "a", Description: "other"},
	}
	_, _, err = tools.Register(p, defs, nil)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestRegister_ReusesSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	seen := make(map[string]struct{})

	_, h1, err := tools.Register(p, []tools.Tool{
		{
			Name: "shared", Description: "first",
			Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(`"one"`), nil
			},
		},
	}, seen)
	if err != nil {
		t.Fatal(err)
	}
	raw1, err := h1(ctx, "shared", json.RawMessage("{}"))
	if err != nil || string(raw1) != `"one"` {
		t.Fatalf("h1: %v %s", err, raw1)
	}

	_, h2, err := tools.Register(p, []tools.Tool{
		{
			Name: "shared", Description: "second",
			Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(`"two"`), nil
			},
		},
	}, seen)
	if err != nil {
		t.Fatal(err)
	}
	raw2, err := h2(ctx, "shared", json.RawMessage("{}"))
	if err != nil || string(raw2) != `"two"` {
		t.Fatalf("h2 should use latest Run: %v %s", err, raw2)
	}
}

func TestRegisterOnProvider_ReusesProviderScopedSchemaState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)

	_, h1, err := tools.RegisterOnProvider(p, []tools.Tool{{
		Name:        "shared_provider_tool",
		Description: "first",
		Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`"one"`), nil
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	raw1, err := h1(ctx, "shared_provider_tool", json.RawMessage("{}"))
	if err != nil || string(raw1) != `"one"` {
		t.Fatalf("h1: %v %s", err, raw1)
	}

	_, h2, err := tools.RegisterOnProvider(p, []tools.Tool{{
		Name:        "shared_provider_tool",
		Description: "second",
		Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`"two"`), nil
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	raw2, err := h2(ctx, "shared_provider_tool", json.RawMessage("{}"))
	if err != nil || string(raw2) != `"two"` {
		t.Fatalf("h2: %v %s", err, raw2)
	}
}

func TestRegister_WithParametersJSON(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	schema, err := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"n": map[string]any{"type": "number"},
		},
		"required": []any{"n"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = tools.Register(p, []tools.Tool{
		{
			Name: "sum", Description: "add",
			Parameters: schema,
			Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(`{}`), nil
			},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegister_UpdatesParametersOnReuse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	seen := make(map[string]struct{})
	s1, _ := json.Marshal(map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}})
	s2, _ := json.Marshal(map[string]any{"type": "object", "properties": map[string]any{"b": map[string]any{"type": "integer"}}})
	_, _, err = tools.Register(p, []tools.Tool{
		{Name: "t", Description: "v1", Parameters: s1, Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return nil, nil
		}},
	}, seen)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = tools.Register(p, []tools.Tool{
		{Name: "t", Description: "v2", Parameters: s2, Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return nil, nil
		}},
	}, seen)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegister_Handler(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.com/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	names, h, err := tools.Register(p, []tools.Tool{
		{
			Name: "ping", Description: "p",
			Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(`"pong"`), nil
			},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "ping" {
		t.Fatalf("names=%v", names)
	}
	raw, err := h(context.Background(), "ping", json.RawMessage("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `"pong"` {
		t.Fatalf("got %s", raw)
	}
	_, err = h(context.Background(), "missing", json.RawMessage("{}"))
	if err == nil {
		t.Fatal("expected error")
	}
}
