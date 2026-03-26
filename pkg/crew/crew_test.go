package crew_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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
	"github.com/sunqirui1987/xagent/pkg/knowledge"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

func firstSystemTextFromOpenAIChatBody(body []byte) string {
	var req struct {
		Messages []json.RawMessage `json:"messages"`
	}
	if json.Unmarshal(body, &req) != nil {
		return ""
	}
	for _, raw := range req.Messages {
		var msg struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.Role != "system" {
			continue
		}
		var s string
		if json.Unmarshal(msg.Content, &s) == nil && s != "" {
			return s
		}
		var parts []struct {
			Text string `json:"text"`
		}
		if json.Unmarshal(msg.Content, &parts) == nil {
			var b strings.Builder
			for _, p := range parts {
				b.WriteString(p.Text)
			}
			return b.String()
		}
	}
	return ""
}

func lastUserTextFromOpenAIChatBody(body []byte) string {
	var req struct {
		Messages []json.RawMessage `json:"messages"`
	}
	if json.Unmarshal(body, &req) != nil {
		return ""
	}
	var last string
	for _, raw := range req.Messages {
		var msg struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.Role != "user" {
			continue
		}
		var s string
		if json.Unmarshal(msg.Content, &s) == nil && s != "" {
			last = s
			continue
		}
		var parts []struct {
			Text string `json:"text"`
		}
		if json.Unmarshal(msg.Content, &parts) == nil {
			for _, p := range parts {
				last += p.Text
			}
		}
	}
	return last
}

type failPutStore struct {
	err error
}

func (s failPutStore) Put(ctx context.Context, key, value string) error {
	_ = ctx
	_ = key
	_ = value
	return s.err
}

func (s failPutStore) Get(ctx context.Context, key string) (string, bool) {
	_ = ctx
	_ = key
	return "", false
}

func lastUserMessageHasImageURLPrefix(body []byte, prefix string) bool {
	var req struct {
		Messages []json.RawMessage `json:"messages"`
	}
	if json.Unmarshal(body, &req) != nil {
		return false
	}
	for i := len(req.Messages) - 1; i >= 0; i-- {
		raw := req.Messages[i]
		var msg struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.Role != "user" {
			continue
		}
		var parts []struct {
			Type     string `json:"type"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		}
		if json.Unmarshal(msg.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			if p.Type == "image_url" && strings.HasPrefix(p.ImageURL.URL, prefix) {
				return true
			}
		}
	}
	return false
}

func TestCrewKickoff_InputFilesImage(t *testing.T) {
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

	var sawBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		sawBody = b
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
	ag := &crew.Agent{Role: "Worker", Goal: "Describe"}
	task := &crew.Task{
		Description: "What is this?",
		Agent:       ag,
		InputFiles:  []inputs.FileInput{{Path: path}},
	}
	c := &crew.Crew{
		Tasks:    []*crew.Task{task},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !lastUserMessageHasImageURLPrefix(sawBody, "data:image/png;base64,") {
		t.Fatalf("expected image_url data URI in user message, body=%s", string(sawBody))
	}
}

func TestCrewKickoff_SequentialToolThenText(t *testing.T) {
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
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "c1",
							"type": "function",
							"function": {"name": "add", "arguments": "{\"a\":1,\"b\":2}"}
						}]
					}
				}]
			}`))
			return
			/* final assistant text for first task */
		}
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": { "role": "assistant", "content": "The sum is 3." }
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

	add := tools.Tool{
		Name:        "add",
		Description: "Add a and b.",
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var in struct {
				A int `json:"a"`
				B int `json:"b"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return nil, err
			}
			return json.Marshal(map[string]int{"sum": in.A + in.B})
		},
	}
	ag := &crew.Agent{Role: "Math", Goal: "Compute", Tools: []tools.Tool{add}}
	c := &crew.Crew{
		Tasks: []*crew.Task{
			{Description: "Compute 1+2 using add.", Agent: ag},
		},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	out, err := c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Tasks) != 1 {
		t.Fatalf("tasks: %d", len(out.Tasks))
	}
	if !strings.Contains(out.Tasks[0].Raw, "3") {
		t.Fatalf("output %q", out.Tasks[0].Raw)
	}
}

func TestCrewKickoff_taskContextOnlySelectedDeps(t *testing.T) {
	t.Parallel()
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
		var content string
		switch n {
		case 1:
			content = "OUT_ZERO_SECRET"
		case 2:
			content = "OUT_ONE_SECRET"
		case 3:
			content = "done"
		default:
			t.Errorf("unexpected call %d", n)
		}
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": content},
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	t0 := &crew.Task{Description: "FIRST_TASK_UNIQUE", Agent: ag}
	t1 := &crew.Task{Description: "SECOND_TASK_UNIQUE", Agent: ag}
	t2 := &crew.Task{Description: "THIRD_TASK_UNIQUE", Agent: ag, Context: []*crew.Task{t1}}

	c := &crew.Crew{
		Tasks:    []*crew.Task{t0, t1, t2},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("expected 3 LLM calls, got %d", n)
	}
	if len(bodies) < 3 {
		t.Fatal("missing request bodies")
	}
	user3 := lastUserTextFromOpenAIChatBody(bodies[2])
	if !strings.Contains(user3, "OUT_ONE_SECRET") {
		t.Fatalf("third task should see t1 output: %q", user3)
	}
	if strings.Contains(user3, "OUT_ZERO_SECRET") {
		t.Fatalf("third task should not see t0 output: %q", user3)
	}
}

func TestCrewKickoff_hierarchicalUsesManagerSystemPrompt(t *testing.T) {
	t.Parallel()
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

	boss := &crew.Agent{Role: "Boss", Goal: "Coordinate"}
	worker := &crew.Agent{Role: "Worker", Goal: "Execute"}
	c := &crew.Crew{
		Manager: boss,
		Agents:  []*crew.Agent{boss, worker},
		Tasks: []*crew.Task{
			{Description: "Ship feature X.", ExpectedOutput: "Summary.", Agent: worker},
		},
		Process:  crew.Hierarchical,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 LLM call, got %d", n)
	}
	sys := firstSystemTextFromOpenAIChatBody(bodies[0])
	if !strings.Contains(sys, "You are Boss.") {
		t.Fatalf("system should be manager, got %q", sys)
	}
	if strings.Contains(sys, "You are Worker.") {
		t.Fatalf("system must not be specialist in hierarchical step: %q", sys)
	}
}

func TestCrewKickoff_HierarchicalDelegationBindsOriginalTask(t *testing.T) {
	t.Parallel()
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
								"arguments": "{\"coworker_role\":\"Worker\",\"task\":\"Please take a look.\",\"context\":\"\"}"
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
	worker := &crew.Agent{Role: "Worker", Goal: "Execute"}
	task := &crew.Task{
		Description:    "Use cut_runtime with a=420 and b=90, then report the remaining runtime in Chinese.",
		ExpectedOutput: "Mention that the remaining runtime is 330 seconds.",
		Agent:          worker,
	}
	c := &crew.Crew{
		Manager:  manager,
		Agents:   []*crew.Agent{manager, worker},
		Tasks:    []*crew.Task{task},
		Process:  crew.Hierarchical,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	out, err := c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("expected 3 LLM calls, got %d", n)
	}
	if got := out.Tasks[0].Raw; got != "manager-final" {
		t.Fatalf("final output = %q", got)
	}
	delegatedUser := lastUserTextFromOpenAIChatBody(bodies[1])
	if !strings.Contains(delegatedUser, "a=420") || !strings.Contains(delegatedUser, "b=90") {
		t.Fatalf("delegated task lost concrete inputs: %q", delegatedUser)
	}
	if !strings.Contains(delegatedUser, "remaining runtime is 330 seconds") {
		t.Fatalf("delegated task lost expected output guidance: %q", delegatedUser)
	}
}

func TestCrewKickoff_HierarchicalTwoTasksNoDuplicateToolPanic(t *testing.T) {
	t.Parallel()
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		n++
		w.Header().Set("Content-Type", "application/json")
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": "task done"},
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

	lead := &crew.Agent{Role: "Lead", Goal: "Coordinate"}
	a1 := &crew.Agent{Role: "A1", Goal: "Do one"}
	a2 := &crew.Agent{Role: "A2", Goal: "Do two"}

	c := &crew.Crew{
		Manager: lead,
		Agents:  []*crew.Agent{lead, a1, a2},
		Tasks: []*crew.Task{
			{Description: "First task.", Agent: a1},
			{Description: "Second task.", Agent: a2},
		},
		Process:  crew.Hierarchical,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected 2 LLM calls (one per hierarchical task), got %d", n)
	}
}

func TestCrewKickoff_SkipsTaskWhenShouldRunFalse(t *testing.T) {
	t.Parallel()
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		n++
		w.Header().Set("Content-Type", "application/json")
		content := "first-done"
		if n == 2 {
			content = "third-done"
		}
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": content},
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	t0 := &crew.Task{Description: "Always run", Agent: ag}
	t1 := &crew.Task{
		Description: "Skipped",
		Agent:       ag,
		ShouldRun: func(outputs map[*crew.Task]string) bool {
			return false
		},
	}
	t2 := &crew.Task{Description: "After skip", Agent: ag}

	c := &crew.Crew{
		Tasks:    []*crew.Task{t0, t1, t2},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	out, err := c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected 2 LLM calls (skip middle task), got %d", n)
	}
	if len(out.Tasks) != 3 {
		t.Fatalf("tasks: %d", len(out.Tasks))
	}
	if out.Tasks[0].Raw != "first-done" {
		t.Fatalf("task0: %q", out.Tasks[0].Raw)
	}
	if out.Tasks[1].Raw != "" {
		t.Fatalf("skipped task should have empty raw: %q", out.Tasks[1].Raw)
	}
	if out.Tasks[2].Raw != "third-done" {
		t.Fatalf("task2: %q", out.Tasks[2].Raw)
	}
}

func TestCrewKickoff_MemoryPutErrorFailsKickoff(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	c := &crew.Crew{
		Tasks: []*crew.Task{
			{Description: "Do work", Agent: ag},
		},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Memory:   failPutStore{err: errors.New("disk full")},
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "memory put") || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("err=%v", err)
	}
}

func TestCrewKickoff_ParallelMemoryPutErrorFailsKickoff(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	c := &crew.Crew{
		Tasks: []*crew.Task{
			{Description: "Do work", Agent: ag},
		},
		Process:  crew.Parallel,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Memory:   failPutStore{err: errors.New("disk full")},
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "memory put") || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("err=%v", err)
	}
}

type stubRetriever struct {
	chunks []knowledge.Chunk
}

func (s stubRetriever) Retrieve(ctx context.Context, query string, limit int) ([]knowledge.Chunk, error) {
	_ = ctx
	_ = query
	if limit > 0 && len(s.chunks) > limit {
		return append([]knowledge.Chunk(nil), s.chunks[:limit]...), nil
	}
	return append([]knowledge.Chunk(nil), s.chunks...), nil
}

func TestCrewKickoff_KnowledgeInUserMessage(t *testing.T) {
	t.Parallel()
	var lastUser string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		lastUser = lastUserTextFromOpenAIChatBody(b)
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	task := &crew.Task{Description: "Do the thing", ExpectedOutput: "One line", Agent: ag}
	c := &crew.Crew{
		Tasks:                  []*crew.Task{task},
		Process:                crew.Sequential,
		Provider:               p,
		Model:                  xai.Model("fake-model"),
		Knowledge:              stubRetriever{chunks: []knowledge.Chunk{{Content: "REF-CHUNK-99", Source: "wiki"}}},
		KnowledgeRetrieveLimit: 3,
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lastUser, "Knowledge context (retrieved):") {
		t.Fatalf("missing knowledge preamble: %q", lastUser)
	}
	if !strings.Contains(lastUser, "REF-CHUNK-99") {
		t.Fatalf("missing chunk in user message: %q", lastUser)
	}
	if !strings.Contains(lastUser, "[wiki]") {
		t.Fatalf("missing source label: %q", lastUser)
	}
}

func TestCrewKickoff_GuardrailAndOutputPath(t *testing.T) {
	t.Parallel()
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		n++
		w.Header().Set("Content-Type", "application/json")
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": "model-out"},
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

	outPath := filepath.Join(t.TempDir(), "task_out.txt")
	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	task := &crew.Task{
		Description: "x",
		Agent:       ag,
		OutputPath:  outPath,
		Guardrail: func(ctx context.Context, raw string) (string, error) {
			_ = ctx
			return "[" + raw + "]", nil
		},
	}
	c := &crew.Crew{
		Tasks:    []*crew.Task{task},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	out, err := c.Kickoff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("calls: %d", n)
	}
	if out.Tasks[0].Raw != "[model-out]" {
		t.Fatalf("guardrail not applied to output: %q", out.Tasks[0].Raw)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[model-out]" {
		t.Fatalf("file: %q", b)
	}
}

func TestCrewKickoff_GuardrailErrorFailsKickoff(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": "stop",
				"message":       map[string]any{"role": "assistant", "content": "x"},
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

	ag := &crew.Agent{Role: "Worker", Goal: "Execute"}
	task := &crew.Task{
		Description: "x",
		Agent:       ag,
		Guardrail: func(ctx context.Context, raw string) (string, error) {
			_ = ctx
			_ = raw
			return "", errGuardrailTest
		},
	}
	c := &crew.Crew{
		Tasks:    []*crew.Task{task},
		Process:  crew.Sequential,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Loop: llm.LoopConfig{
			MaxToolRounds:  3,
			HasTemperature: true,
			Temperature:    0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "guardrail") {
		t.Fatalf("err: %v", err)
	}
}

var errGuardrailTest = errors.New("guardrail refused")
