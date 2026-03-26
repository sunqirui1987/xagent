package inputs_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestFileInput_Validate(t *testing.T) {
	t.Parallel()
	if err := (inputs.FileInput{}).Validate(); err == nil {
		t.Fatal("expected error")
	}
	if err := (inputs.FileInput{Path: "/a", URL: "http://b"}).Validate(); err == nil {
		t.Fatal("expected error")
	}
	if err := (inputs.FileInput{Data: []byte("x")}).Validate(); err == nil {
		t.Fatal("expected MIME required")
	}
	if err := (inputs.FileInput{Path: "/nope", Data: []byte("x"), MIME: "text/plain"}).Validate(); err == nil {
		t.Fatal("expected only one source")
	}
}

func TestBuildUserMessage_imageFile(t *testing.T) {
	t.Parallel()
	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "one.png")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	svc, err := openai.NewV1(ctx, "openai-v1:base=http://127.0.0.1:9/v1/&key=k")
	if err != nil {
		t.Fatal(err)
	}
	p := svc.(llm.Provider)
	mb, err := inputs.BuildUserMessage(ctx, p, "describe", nil, []inputs.FileInput{{Path: path}})
	if err != nil {
		t.Fatal(err)
	}
	_ = mb
	// Exercise MsgBuilder chain against real openai implementation
	var _ xai.MsgBuilder = mb
}
