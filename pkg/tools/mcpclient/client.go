// Package mcpclient bridges Model Context Protocol tools to xagent pkg/tools.Tool (crewai-tools MCP consumer).
package mcpclient

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sunqirui1987/xagent/pkg/tools"
)

func listToolsPaged(ctx context.Context, s *mcpsdk.ClientSession) ([]*mcpsdk.Tool, error) {
	var out []*mcpsdk.Tool
	var cur string
	for {
		res, err := s.ListTools(ctx, &mcpsdk.ListToolsParams{Cursor: cur})
		if err != nil {
			return nil, err
		}
		out = append(out, res.Tools...)
		if res.NextCursor == "" {
			break
		}
		cur = res.NextCursor
	}
	return out, nil
}

func schemaToJSON(t *mcpsdk.Tool) json.RawMessage {
	if t == nil || t.InputSchema == nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	b, err := json.Marshal(t.InputSchema)
	if err != nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	return b
}

func callResultToJSON(r *mcpsdk.CallToolResult) (json.RawMessage, error) {
	if r == nil {
		return json.RawMessage(`{}`), nil
	}
	var texts []string
	for _, c := range r.Content {
		switch v := c.(type) {
		case *mcpsdk.TextContent:
			texts = append(texts, v.Text)
		default:
			b, err := json.Marshal(c)
			if err != nil {
				continue
			}
			texts = append(texts, string(b))
		}
	}
	wrap := map[string]any{
		"text":              strings.Join(texts, "\n"),
		"structuredContent": r.StructuredContent,
		"isError":           r.IsError,
	}
	return json.Marshal(wrap)
}

// ConnectCommand launches cmd as an MCP server over stdio and returns tools.Tool definitions backed by the session.
// The returned *mcpsdk.ClientSession must be closed when done (stops the subprocess).
func ConnectCommand(ctx context.Context, cmd *exec.Cmd) ([]tools.Tool, *mcpsdk.ClientSession, error) {
	cli := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "xagent-mcp-client", Version: "0.1"}, nil)
	tr := &mcpsdk.CommandTransport{Command: cmd}
	sess, err := cli.Connect(ctx, tr, nil)
	if err != nil {
		return nil, nil, err
	}
	mtools, err := listToolsPaged(ctx, sess)
	if err != nil {
		_ = sess.Close()
		return nil, nil, err
	}
	var defs []tools.Tool
	for _, mt := range mtools {
		mt := mt
		toolName := mt.Name
		defs = append(defs, tools.Tool{
			Name:        toolName,
			Description: mt.Description,
			Parameters:  schemaToJSON(mt),
			Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var argMap map[string]any
				if len(args) > 0 && string(args) != "null" {
					if err := json.Unmarshal(args, &argMap); err != nil {
						return nil, err
					}
				}
				if argMap == nil {
					argMap = map[string]any{}
				}
				res, err := sess.CallTool(ctx, &mcpsdk.CallToolParams{Name: toolName, Arguments: argMap})
				if err != nil {
					return nil, err
				}
				return callResultToJSON(res)
			},
		})
	}
	return defs, sess, nil
}
