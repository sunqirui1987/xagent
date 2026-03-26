// Package xaiprovider bridges an xai chat Service (often constructed by an internal billing/routing
// layer such as xaiprovider) to xagent's llm.Provider used by crew and flow.
package xaiprovider

import (
	"fmt"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

// FromService returns svc as llm.Provider when the concrete type implements the subset
// of xai.Service that xagent requires (Gen, GenStream, Params, Options, messages, ToolDef, Texts).
//
// Most OpenAI-compatible *openai.Service values satisfy this automatically. If your xaiprovider
// returns a wrapper, ensure it forwards those methods or use a small adapter type in your
// product module and pass it here.
func FromService(svc xai.Service) (llm.Provider, error) {
	if svc == nil {
		return nil, fmt.Errorf("xaiprovider: nil Service")
	}
	p, ok := svc.(llm.Provider)
	if !ok {
		return nil, fmt.Errorf("xaiprovider: %T does not implement llm.Provider", svc)
	}
	return p, nil
}
