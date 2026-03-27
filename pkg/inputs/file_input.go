// Package inputs models multimodal attachments (crewai-files-style) for crew tasks.
package inputs

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

var defaultRemoteHTTPClient = &http.Client{Timeout: 15 * time.Second}

// FileInput is one attachment: local path, HTTP(S) URL, or raw bytes (MIME required).
// Exactly one of Path, URL, or non-empty Data should be set.
type FileInput struct {
	Path string
	URL  string
	Data []byte
	MIME string
}

// Validate checks that exactly one source field is set and MIME is present for raw Data.
func (f FileInput) Validate() error {
	return f.validate()
}

func (f FileInput) validate() error {
	n := 0
	if f.Path != "" {
		n++
	}
	if f.URL != "" {
		n++
	}
	if len(f.Data) > 0 {
		n++
	}
	if n != 1 {
		return fmt.Errorf("inputs: exactly one of Path, URL, or Data must be set")
	}
	if len(f.Data) > 0 && strings.TrimSpace(f.MIME) == "" {
		return fmt.Errorf("inputs: MIME is required when Data is set")
	}
	return nil
}

func (f FileInput) materialize(ctx context.Context) ([]byte, string, error) {
	return f.materializeWithClient(ctx, defaultRemoteHTTPClient)
}

func (f FileInput) materializeWithClient(ctx context.Context, client *http.Client) ([]byte, string, error) {
	if err := f.validate(); err != nil {
		return nil, "", err
	}
	if client == nil {
		client = defaultRemoteHTTPClient
	}
	switch {
	case len(f.Data) > 0:
		return f.Data, f.MIME, nil
	case f.Path != "":
		b, err := os.ReadFile(f.Path)
		if err != nil {
			return nil, "", err
		}
		mime := f.MIME
		if mime == "" {
			mime = mimeByPath(f.Path)
		}
		return b, mime, nil
	default:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
		if err != nil {
			return nil, "", err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, "", fmt.Errorf("inputs: GET %s: %s", f.URL, resp.Status)
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		if err != nil {
			return nil, "", err
		}
		mime := f.MIME
		if mime == "" && resp.Header.Get("Content-Type") != "" {
			mime = strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
		}
		if mime == "" {
			mime = mimeByPath(f.URL)
		}
		return b, mime, nil
	}
}

func mimeByPath(p string) string {
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".txt", ".md", ".go", ".json", ".yaml", ".yml", ".csv":
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

func imageTypeFromMIME(m string) (xai.ImageType, bool) {
	base := strings.TrimSpace(strings.Split(m, ";")[0])
	switch base {
	case "image/jpeg", "image/jpg":
		return xai.ImageJPEG, true
	case "image/png":
		return xai.ImagePNG, true
	case "image/gif":
		return xai.ImageGIF, true
	case "image/webp":
		return xai.ImageWebP, true
	default:
		return "", false
	}
}

// BuildUserMessage appends crew-level then task-level files after the text block (multimodal user message).
func BuildUserMessage(ctx context.Context, p llm.Provider, text string, crewFiles, taskFiles []FileInput) (xai.MsgBuilder, error) {
	mb := p.UserMsg().Text(text)
	all := append(append([]FileInput(nil), crewFiles...), taskFiles...)
	for _, f := range all {
		var err error
		mb, err = appendFileToMsg(ctx, p, mb, f)
		if err != nil {
			return nil, err
		}
	}
	return mb, nil
}

func appendFileToMsg(ctx context.Context, p llm.Provider, mb xai.MsgBuilder, f FileInput) (xai.MsgBuilder, error) {
	if f.Path == "" && f.URL == "" && len(f.Data) == 0 {
		return mb, nil
	}
	b, mime, err := f.materialize(ctx)
	if err != nil {
		return nil, err
	}
	baseMIME := strings.TrimSpace(strings.Split(mime, ";")[0])

	if strings.HasPrefix(baseMIME, "text/") || baseMIME == "text/plain" {
		s := string(b)
		if !utf8.ValidString(s) {
			return nil, fmt.Errorf("inputs: text file is not valid UTF-8 (path/url may be binary)")
		}
		label := f.Path
		if label == "" {
			label = f.URL
		}
		if label == "" {
			label = "inline"
		}
		return mb.Text("\n\n---\nAttached text file: " + label + "\n" + s), nil
	}

	if im, ok := imageTypeFromMIME(mime); ok {
		if f.URL != "" && strings.HasPrefix(f.URL, "http") {
			return mb.ImageURL(im, f.URL), nil
		}
		if native, ok := nativeImageDataForProvider(p, im, attachmentDisplayName(f), b); ok {
			return mb.Image(native), nil
		}
		dataURL := "data:" + string(im) + ";base64," + base64.StdEncoding.EncodeToString(b)
		return mb.ImageURL(im, dataURL), nil
	}

	if baseMIME == "application/pdf" {
		if f.URL != "" && strings.HasPrefix(f.URL, "http") {
			return mb.DocURL(xai.DocPDF, f.URL), nil
		}
		if native, ok := nativeDocDataForProvider(p, xai.DocPDF, attachmentDisplayName(f), b); ok {
			return mb.Doc(native), nil
		}
		dataURL := "data:application/pdf;base64," + base64.StdEncoding.EncodeToString(b)
		return mb.DocURL(xai.DocPDF, dataURL), nil
	}

	return nil, fmt.Errorf("inputs: unsupported MIME %q (supported: images, pdf, text/*)", mime)
}

func attachmentDisplayName(f FileInput) string {
	label := f.Path
	if label == "" {
		label = f.URL
	}
	if label == "" {
		return "inline"
	}
	base := filepath.Base(label)
	if base == "." || base == string(filepath.Separator) || base == "" {
		return label
	}
	return base
}

func nativeImageDataForProvider(p llm.Provider, mime xai.ImageType, displayName string, data []byte) (xai.ImageData, bool) {
	if !supportsNativeBinaryParts(p) {
		return nil, false
	}
	img := p.Images().FromBytes(mime, displayName, data)
	return img, img != nil
}

func nativeDocDataForProvider(p llm.Provider, mime xai.DocumentType, displayName string, data []byte) (xai.DocumentData, bool) {
	if !supportsNativeBinaryParts(p) {
		return nil, false
	}
	doc := p.Docs().FromBytes(mime, displayName, data)
	return doc, doc != nil
}

func supportsNativeBinaryParts(p llm.Provider) bool {
	if p == nil {
		return false
	}
	t := reflect.TypeOf(p)
	if t == nil {
		return false
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.PkgPath() + "." + t.Name() {
	case "github.com/goplus/xai/spec/openai.Service",
		"github.com/goplus/xai/spec/audio.Service",
		"github.com/goplus/xai/spec/kling.Service",
		"github.com/goplus/xai/spec/vidu.Service":
		return false
	default:
		return true
	}
}
