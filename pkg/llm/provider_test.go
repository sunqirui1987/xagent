package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestRunToolLoop_MockChatServer(t *testing.T) {
	t.Parallel()
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		n++
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-test-tool",
				"choices": [{
					"index": 0,
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "call_1",
							"type": "function",
							"function": {
								"name": "get_weather",
								"arguments": "{\"city\":\"Shanghai\"}"
							}
						}]
					}
				}]
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-test-done",
			"choices": [{
				"index": 0,
				"finish_reason": "stop",
				"message": {
					"role": "assistant",
					"content": "Shanghai is sunny and 26C."
				}
			}]
		}`))
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	uri := "openai-v1:base=" + srv.URL + "/v1/&key=test"
	svc, err := openai.NewV1(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	p.ToolDef("get_weather").Description("Get weather for a city")

	toolNames := []string{"get_weather"}
	handler := func(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
		if name != "get_weather" {
			t.Fatalf("unexpected tool %s", name)
		}
		return json.RawMessage(`{"temp_c":26,"condition":"sunny"}`), nil
	}
	history := []xai.MsgBuilder{p.UserMsg().Text("What's the weather?")}
	got, err := llm.RunToolLoop(ctx, p, llm.LoopConfig{
		Model:          "gpt-fake",
		System:         "You are a helpful assistant.",
		MaxToolRounds:  4,
		HasTemperature: true,
		Temperature:    0,
	}, history, toolNames, handler)
	if err != nil {
		t.Fatal(err)
	}
	if got != "Shanghai is sunny and 26C." {
		t.Fatalf("final text = %q", got)
	}
	if n != 2 {
		t.Fatalf("expected 2 HTTP calls, got %d", n)
	}
}

func TestRunToolLoop_Callbacks(t *testing.T) {
	t.Parallel()
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		n++
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-cb1",
				"choices": [{
					"index": 0,
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "call_1",
							"type": "function",
							"function": {
								"name": "get_weather",
								"arguments": "{\"city\":\"Shanghai\"}"
							}
						}]
					}
				}]
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-cb2",
			"choices": [{
				"index": 0,
				"finish_reason": "stop",
				"message": {
					"role": "assistant",
					"content": "done"
				}
			}]
		}`))
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base="+srv.URL+"/v1/&key=test")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	p.ToolDef("get_weather").Description("weather")

	var starts, texts, tStart, tEnd, finals int
	var lastText string
	got, err := llm.RunToolLoop(ctx, p, llm.LoopConfig{
		Model:         "gpt-fake",
		MaxToolRounds: 4,
		Callbacks: &llm.LoopCallbacks{
			LLMRequestStart: func(ctx context.Context, round int, agent string) {
				_ = agent
				starts++
			},
			AssistantText: func(ctx context.Context, round int, agent, text string) {
				_ = agent
				texts++
				lastText = text
			},
			ToolCallStart: func(ctx context.Context, round int, agent string, call xai.ToolUse) {
				_ = agent
				tStart++
				if call.Name != "get_weather" {
					t.Fatalf("tool name %q", call.Name)
				}
			},
			ToolCallEnd: func(ctx context.Context, round int, agent string, call xai.ToolUse, result json.RawMessage, runErr error) {
				_ = agent
				tEnd++
				if runErr != nil {
					t.Fatal(runErr)
				}
			},
			AssistantFinal: func(ctx context.Context, agent, text string) {
				_ = agent
				finals++
				lastText = text
			},
		},
	}, []xai.MsgBuilder{p.UserMsg().Text("hi")}, []string{"get_weather"}, func(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{}`), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "done" {
		t.Fatalf("got %q", got)
	}
	if starts != 2 || texts != 2 || tStart != 1 || tEnd != 1 || finals != 1 {
		t.Fatalf("callbacks starts=%d texts=%d tStart=%d tEnd=%d finals=%d lastText=%q",
			starts, texts, tStart, tEnd, finals, lastText)
	}
}

func TestRunToolLoop_MaxRounds(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-loop",
			"choices": [{
				"index": 0,
				"finish_reason": "tool_calls",
				"message": {
					"role": "assistant",
					"content": "",
					"tool_calls": [{
						"id": "call_x",
						"type": "function",
						"function": {
							"name": "noop",
							"arguments": "{}"
						}
					}]
				}
			}]
		}`))
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base="+srv.URL+"/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	p.ToolDef("noop").Description("noop")

	_, err = llm.RunToolLoop(ctx, p, llm.LoopConfig{
		Model:         "m",
		MaxToolRounds: 1,
	}, []xai.MsgBuilder{p.UserMsg().Text("hi")}, []string{"noop"}, func(ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{}`), nil
	})
	if !errors.Is(err, llm.ErrMaxToolRounds) {
		t.Fatalf("expected ErrMaxToolRounds, got %v", err)
	}
}
