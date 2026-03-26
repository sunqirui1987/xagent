package inputs

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestFileInputMaterializeWithClient_RemoteTextSuccess(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("hello remote"))
	}))
	t.Cleanup(srv.Close)

	b, mime, err := (FileInput{URL: srv.URL}).materializeWithClient(context.Background(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello remote" {
		t.Fatalf("body=%q", b)
	}
	if mime != "text/plain" {
		t.Fatalf("mime=%q", mime)
	}
}

func TestFileInputMaterializeWithClient_RemoteStatusError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	_, _, err := (FileInput{URL: srv.URL}).materializeWithClient(context.Background(), srv.Client())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "502") {
		t.Fatalf("err=%v", err)
	}
}

func TestFileInputMaterializeWithClient_RemoteTimeout(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	t.Cleanup(srv.Close)

	client := srv.Client()
	client.Timeout = 20 * time.Millisecond
	_, _, err := (FileInput{URL: srv.URL}).materializeWithClient(context.Background(), client)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("err=%v", err)
	}
}

func TestBuildUserMessage_RemoteTextFile(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("attached over http"))
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=http://127.0.0.1:9/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	mb, err := BuildUserMessage(ctx, p, "describe", nil, []FileInput{{URL: srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	var _ xai.MsgBuilder = mb
}
