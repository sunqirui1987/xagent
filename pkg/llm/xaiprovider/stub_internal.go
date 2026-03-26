//go:build xaiprovider

package xaiprovider

// This file exists so teams can add private xaiprovider wiring alongside a go.mod replace
// without breaking default builds (omit -tags=xaiprovider in CI).
//
// Example:
//
//	import internalxai "example.com/xaiprovider/openai"
//	func FromInternal(ctx context.Context, uri string) (llm.Provider, error) {
//		svc, err := internalxai.New(ctx, uri)
//		if err != nil { return nil, err }
//		return FromService(svc)
//	}

const internalBuildTagMarker = true
