package inputs_test

import (
	"context"
	"io"
	"iter"
	"os"
	"path/filepath"
	"testing"

	xai "github.com/goplus/xai/spec"
	"github.com/goplus/xai/spec/openai"

	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/llm"
)

type nativeImageData struct {
	mime xai.ImageType
}

func (d nativeImageData) ImageType() xai.ImageType { return d.mime }

type nativeDocData struct {
	mime xai.DocumentType
}

func (d nativeDocData) DocumentType() xai.DocumentType { return d.mime }

type nativeImageBuilder struct{}

func (b nativeImageBuilder) From(mime xai.ImageType, displayName string, src io.Reader) (xai.ImageData, error) {
	return nativeImageData{mime: mime}, nil
}

func (b nativeImageBuilder) FromLocal(mime xai.ImageType, fileName string) (xai.ImageData, error) {
	return nativeImageData{mime: mime}, nil
}

func (b nativeImageBuilder) FromBase64(mime xai.ImageType, displayName string, base64 string) (xai.ImageData, error) {
	return nativeImageData{mime: mime}, nil
}

func (b nativeImageBuilder) FromBytes(mime xai.ImageType, displayName string, data []byte) xai.ImageData {
	return nativeImageData{mime: mime}
}

type nativeDocBuilder struct{}

func (b nativeDocBuilder) From(mime xai.DocumentType, displayName string, src io.Reader) (xai.DocumentData, error) {
	return nativeDocData{mime: mime}, nil
}

func (b nativeDocBuilder) FromLocal(mime xai.DocumentType, fileName string) (xai.DocumentData, error) {
	return nativeDocData{mime: mime}, nil
}

func (b nativeDocBuilder) FromBase64(mime xai.DocumentType, displayName string, base64 string) (xai.DocumentData, error) {
	return nativeDocData{mime: mime}, nil
}

func (b nativeDocBuilder) FromBytes(mime xai.DocumentType, displayName string, data []byte) xai.DocumentData {
	return nativeDocData{mime: mime}
}

func (b nativeDocBuilder) PlainText(text string) xai.DocumentData {
	return nativeDocData{mime: xai.DocPDF}
}

type nativeMsgBuilder struct {
	texts        []string
	imageCalls   int
	imageURLs    []string
	documentCall int
}

func (b *nativeMsgBuilder) Text(text string) xai.MsgBuilder {
	b.texts = append(b.texts, text)
	return b
}

func (b *nativeMsgBuilder) Image(image xai.ImageData) xai.MsgBuilder {
	b.imageCalls++
	return b
}

func (b *nativeMsgBuilder) ImageURL(mime xai.ImageType, url string) xai.MsgBuilder {
	b.imageURLs = append(b.imageURLs, url)
	return b
}

func (b *nativeMsgBuilder) ImageFile(mime xai.ImageType, fileID string) xai.MsgBuilder { return b }
func (b *nativeMsgBuilder) Doc(doc xai.DocumentData) xai.MsgBuilder {
	b.documentCall++
	return b
}

func (b *nativeMsgBuilder) DocURL(mime xai.DocumentType, url string) xai.MsgBuilder     { return b }
func (b *nativeMsgBuilder) DocFile(mime xai.DocumentType, fileID string) xai.MsgBuilder { return b }
func (b *nativeMsgBuilder) Part(part xai.Part) xai.MsgBuilder                           { return b }
func (b *nativeMsgBuilder) Thinking(v xai.Thinking) xai.MsgBuilder                      { return b }
func (b *nativeMsgBuilder) ToolUse(v xai.ToolUse) xai.MsgBuilder                        { return b }
func (b *nativeMsgBuilder) ToolResult(v xai.ToolResult) xai.MsgBuilder                  { return b }
func (b *nativeMsgBuilder) Compaction(data string) xai.MsgBuilder                       { return b }

type nativeTextBuilder struct{}

func (b nativeTextBuilder) Text(text string) xai.TextBuilder { return b }

type nativeCapableProvider struct {
	msg *nativeMsgBuilder
}

func (p *nativeCapableProvider) Features() xai.Feature { return xai.FeatureGen | xai.FeatureGenStream }
func (p *nativeCapableProvider) Gen(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) (xai.GenResponse, error) {
	return nil, nil
}

func (p *nativeCapableProvider) GenStream(ctx context.Context, params xai.ParamBuilder, opts xai.OptionBuilder) iter.Seq2[xai.GenResponse, error] {
	return func(yield func(xai.GenResponse, error) bool) {}
}

func (p *nativeCapableProvider) Params() xai.ParamBuilder              { return nil }
func (p *nativeCapableProvider) Options() xai.OptionBuilder            { return nil }
func (p *nativeCapableProvider) Images() xai.ImageBuilder              { return nativeImageBuilder{} }
func (p *nativeCapableProvider) Docs() xai.DocumentBuilder             { return nativeDocBuilder{} }
func (p *nativeCapableProvider) UserMsg() xai.MsgBuilder               { p.msg = &nativeMsgBuilder{}; return p.msg }
func (p *nativeCapableProvider) AssistantMsg() xai.MsgBuilder          { return &nativeMsgBuilder{} }
func (p *nativeCapableProvider) ToolDef(name string) xai.Tool          { return nil }
func (p *nativeCapableProvider) Tool(name string) xai.Tool             { return nil }
func (p *nativeCapableProvider) Texts(texts ...string) xai.TextBuilder { return nativeTextBuilder{} }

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

func TestBuildUserMessage_UsesNativeBinaryBuildersWhenAvailable(t *testing.T) {
	t.Parallel()

	png := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	path := filepath.Join(t.TempDir(), "native.png")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}

	p := &nativeCapableProvider{}
	mb, err := inputs.BuildUserMessage(context.Background(), p, "describe", nil, []inputs.FileInput{{Path: path}})
	if err != nil {
		t.Fatal(err)
	}
	if mb == nil || p.msg == nil {
		t.Fatal("expected native message builder")
	}
	if p.msg.imageCalls != 1 {
		t.Fatalf("native image calls = %d, want 1", p.msg.imageCalls)
	}
	if len(p.msg.imageURLs) != 0 {
		t.Fatalf("expected no image_url fallback, got %v", p.msg.imageURLs)
	}
}
