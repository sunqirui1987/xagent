package crew_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/crew"
	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestCrewKickoff_ParallelIndependentOverlap(t *testing.T) {
	t.Parallel()
	var inFlight atomic.Int32
	var peak atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		v := inFlight.Add(1)
		for {
			cur := peak.Load()
			if int32(v) <= cur {
				break
			}
			if peak.CompareAndSwap(cur, int32(v)) {
				break
			}
		}
		defer inFlight.Add(-1)
		time.Sleep(40 * time.Millisecond)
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

	ag := &crew.Agent{Role: "W", Goal: "G"}
	t0 := &crew.Task{Description: "A", Agent: ag}
	t1 := &crew.Task{Description: "B", Agent: ag}

	c := &crew.Crew{
		Tasks:    []*crew.Task{t0, t1},
		Process:  crew.Parallel,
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
	if peak.Load() < 2 {
		t.Fatalf("expected overlapping LLM calls (peak concurrency %d)", peak.Load())
	}
}

func TestCrewKickoff_ParallelDependsOnEarlierWave(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	var mu sync.Mutex
	var bodies [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		mu.Lock()
		bodies = append(bodies, b)
		mu.Unlock()
		c := n.Add(1)
		w.Header().Set("Content-Type", "application/json")
		content := "first"
		if c >= 3 {
			content = "merged"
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

	ag := &crew.Agent{Role: "W", Goal: "G"}
	t0 := &crew.Task{Description: "wave0-a", Agent: ag}
	t1 := &crew.Task{Description: "wave0-b", Agent: ag}
	t2 := &crew.Task{Description: "merge", Agent: ag, Context: []*crew.Task{t0, t1}}

	c := &crew.Crew{
		Tasks:    []*crew.Task{t0, t1, t2},
		Process:  crew.Parallel,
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
	if n.Load() != 3 {
		t.Fatalf("expected 3 LLM calls, got %d", n.Load())
	}
	if len(out.Tasks) != 3 || out.Tasks[2].Raw != "merged" {
		t.Fatalf("tasks=%+v", out.Tasks)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) < 3 {
		t.Fatal("missing bodies")
	}
	u3 := lastUserTextFromOpenAIChatBody(bodies[2])
	if !strings.Contains(u3, "wave0-a") || !strings.Contains(u3, "wave0-b") {
		t.Fatalf("merge task should see both deps: %q", u3)
	}
}

func TestCrewKickoff_ParallelRejectsManager(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not used", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base="+srv.URL+"/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	ag := &crew.Agent{Role: "W", Goal: "G"}
	c := &crew.Crew{
		Manager:  &crew.Agent{Role: "M", Goal: "G"},
		Process:  crew.Parallel,
		Provider: p,
		Model:    xai.Model("fake-model"),
		Tasks:    []*crew.Task{{Description: "x", Agent: ag}},
		Loop: llm.LoopConfig{
			MaxToolRounds: 3, HasTemperature: true, Temperature: 0,
		},
	}
	_, err = c.Kickoff(ctx)
	if err == nil || !strings.Contains(err.Error(), "Parallel process cannot be used with Crew.Manager") {
		t.Fatalf("err=%v", err)
	}
}
