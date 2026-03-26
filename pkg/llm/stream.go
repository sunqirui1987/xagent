package llm

import (
	"context"
	"strings"

	xai "github.com/goplus/xai/spec"
)

// StreamText performs a single streaming completion (no tool-calling loop).
// Concatenates text deltas from GenStream; tool_use in stream mode is not executed here.
func StreamText(ctx context.Context, p Provider, cfg LoopConfig, history []xai.MsgBuilder, toolNames []string) (string, error) {
	params := chatParams(p, cfg, history, toolNames)
	var b strings.Builder
	for resp, err := range p.GenStream(ctx, params, p.Options()) {
		if err != nil {
			return b.String(), err
		}
		if resp == nil || resp.Len() == 0 {
			continue
		}
		if xai.IsStreamTextDelta(resp) {
			c := resp.At(0)
			for i := 0; i < c.Parts(); i++ {
				b.WriteString(c.Part(i).Text())
			}
			continue
		}
		// Final aggregated message (e.g. after streaming tool_calls): take text only if nothing accumulated yet.
		if b.Len() > 0 {
			continue
		}
		c := resp.At(0)
		for i := 0; i < c.Parts(); i++ {
			b.WriteString(c.Part(i).Text())
		}
	}
	return b.String(), nil
}
