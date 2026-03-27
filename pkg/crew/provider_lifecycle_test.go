package crew_test

import (
	"context"
	"encoding/json"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/crew"
	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

type featureOnlyProvider struct {
	features xai.Feature
}

func (p featureOnlyProvider) Features() xai.Feature { return p.features }

func (p featureOnlyProvider) Gen(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) (xai.GenResponse, error) {
	return nil, nil
}

func (p featureOnlyProvider) GenStream(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) iter.Seq2[xai.GenResponse, error] {
	return func(yield func(xai.GenResponse, error) bool) {}
}

func (p featureOnlyProvider) Params() xai.ParamBuilder     { return nil }
func (p featureOnlyProvider) Options() xai.OptionBuilder   { return nil }
func (p featureOnlyProvider) Images() xai.ImageBuilder     { return nil }
func (p featureOnlyProvider) Docs() xai.DocumentBuilder    { return nil }
func (p featureOnlyProvider) UserMsg() xai.MsgBuilder      { return nil }
func (p featureOnlyProvider) AssistantMsg() xai.MsgBuilder { return nil }
func (p featureOnlyProvider) ToolDef(name string) xai.Tool { return nil }
func (p featureOnlyProvider) Tool(name string) xai.Tool    { return nil }
func (p featureOnlyProvider) Texts(texts ...string) xai.TextBuilder {
	return nil
}

func TestCrewKickoff_RejectsProviderWithoutGen(t *testing.T) {
	t.Parallel()

	c := &crew.Crew{
		Tasks:    []*crew.Task{{Description: "x", Agent: &crew.Agent{Role: "W"}}},
		Process:  crew.Sequential,
		Provider: featureOnlyProvider{},
		Model:    xai.Model("fake-model"),
	}
	_, err := c.Kickoff(context.Background())
	if err == nil || !strings.Contains(err.Error(), "does not support Gen") {
		t.Fatalf("err=%v", err)
	}
}

func TestCrewKickoff_RejectsProviderWithoutGenStreamWhenStreaming(t *testing.T) {
	t.Parallel()

	c := &crew.Crew{
		Tasks:    []*crew.Task{{Description: "x", Agent: &crew.Agent{Role: "W"}}},
		Process:  crew.Sequential,
		Provider: featureOnlyProvider{features: xai.FeatureGen},
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			Stream: true,
		},
	}
	_, err := c.Kickoff(context.Background())
	if err == nil || !strings.Contains(err.Error(), "does not support GenStream") {
		t.Fatalf("err=%v", err)
	}
}

func TestCrewKickoff_SharedProviderAcrossCrewsReusesToolDefinitions(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": "ok"},
			}},
		})
		_, _ = w.Write(resp)
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base="+srv.URL+"/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)

	makeCrew := func() *crew.Crew {
		return &crew.Crew{
			Tasks: []*crew.Task{{
				Description: "Use tool later",
				Agent: &crew.Agent{
					Role: "Worker",
					Tools: []tools.Tool{{
						Name:        "shared_tool",
						Description: "shared",
						Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
							return json.RawMessage(`{"ok":true}`), nil
						},
					}},
				},
			}},
			Process:  crew.Sequential,
			Provider: p,
			Model:    xai.Model("fake-model"),
		}
	}

	if _, err := makeCrew().Kickoff(ctx); err != nil {
		t.Fatalf("first crew kickoff: %v", err)
	}
	if _, err := makeCrew().Kickoff(ctx); err != nil {
		t.Fatalf("second crew kickoff: %v", err)
	}
}

func TestCrewKickoff_SameCrewCanSwitchProvidersAfterToolRegistration(t *testing.T) {
	t.Parallel()

	newProvider := func() llm.Provider {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			resp, _ := json.Marshal(map[string]any{
				"choices": []any{map[string]any{
					"finish_reason": "stop",
					"message":       map[string]any{"role": "assistant", "content": "ok"},
				}},
			})
			_, _ = w.Write(resp)
		}))
		t.Cleanup(srv.Close)

		svc, err := openai.NewV1(context.Background(), "openai-v1:base="+srv.URL+"/v1/&key=k")
		if err != nil {
			t.Fatal(err)
		}
		return svc.(llm.Provider)
	}

	c := &crew.Crew{
		Tasks: []*crew.Task{{
			Description: "Use tool later",
			Agent: &crew.Agent{
				Role: "Worker",
				Tools: []tools.Tool{{
					Name:        "switchable_tool",
					Description: "tool",
					Run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
						return json.RawMessage(`{"ok":true}`), nil
					},
				}},
			},
		}},
		Process:  crew.Sequential,
		Provider: newProvider(),
		Model:    xai.Model("fake-model"),
	}
	if _, err := c.Kickoff(context.Background()); err != nil {
		t.Fatalf("first kickoff: %v", err)
	}

	c.Provider = newProvider()
	if _, err := c.Kickoff(context.Background()); err != nil {
		t.Fatalf("second kickoff after provider switch: %v", err)
	}
}

func TestCrewKickoff_HierarchicalDelegationCarriesInputFiles(t *testing.T) {
	t.Parallel()

	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	path := filepath.Join(t.TempDir(), "one.png")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}

	var bodies [][]byte
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		bodies = append(bodies, b)
		n++
		w.Header().Set("Content-Type", "application/json")
		switch n {
		case 1:
			_, _ = w.Write([]byte(`{
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "delegate_1",
							"type": "function",
							"function": {
								"name": "xagent_delegate_work",
								"arguments": "{\"context\":\"keep the visual details\"}"
							}
						}]
					}
				}]
			}`))
		case 2:
			_, _ = w.Write([]byte(`{
				"choices": [{
					"finish_reason": "stop",
					"message": { "role": "assistant", "content": "worker-done" }
				}]
			}`))
		default:
			_, _ = w.Write([]byte(`{
				"choices": [{
					"finish_reason": "stop",
					"message": { "role": "assistant", "content": "manager-final" }
				}]
			}`))
		}
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base="+srv.URL+"/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)

	manager := &crew.Agent{Role: "Boss", Goal: "Coordinate"}
	worker := &crew.Agent{Role: "Worker", Goal: "Describe images"}
	c := &crew.Crew{
		Manager: manager,
		Agents:  []*crew.Agent{manager, worker},
		Tasks: []*crew.Task{{
			Description: "Look at the attached image and describe it.",
			Agent:       worker,
			InputFiles:  []inputs.FileInput{{Path: path}},
		}},
		Process:  crew.Hierarchical,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds: 3,
		},
	}
	if _, err := c.Kickoff(ctx); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("expected 3 LLM calls, got %d", n)
	}
	if !lastUserMessageHasImageURLPrefix(bodies[1], "data:image/png;base64,") {
		t.Fatalf("delegated worker call lost image attachment: %s", string(bodies[1]))
	}
}
