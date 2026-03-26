package xaiprovider_test

import (
	"context"
	"testing"

	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/llm/xaiprovider"
)

func TestFromService_openaiV1(t *testing.T) {
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=https://example.invalid/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p, err := xaiprovider.FromService(svc)
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("nil provider")
	}
}

func TestFromService_nil(t *testing.T) {
	_, err := xaiprovider.FromService(nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
