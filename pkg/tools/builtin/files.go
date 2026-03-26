// Package builtin provides small crewai-tools-style helpers that map to pkg/tools.Tool.
package builtin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/sunqirui1987/xagent/pkg/tools"
)

const readFileSchema = `{
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "path": { "type": "string", "description": "Absolute or relative path to a UTF-8 text file." }
  },
  "required": ["path"]
}`

const writeFileSchema = `{
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "path": { "type": "string", "description": "File path to write." },
    "content": { "type": "string", "description": "Text content to write." }
  },
  "required": ["path", "content"]
}`

// ReadFileTool returns a tool named "read_file" (crewai-tools-style).
func ReadFileTool() tools.Tool {
	return tools.Tool{
		Name:        "read_file",
		Description: "Read the contents of a UTF-8 text file from disk.",
		Parameters:  json.RawMessage(readFileSchema),
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			_ = ctx
			var in struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				b, _ := json.Marshal(map[string]string{"error": err.Error()})
				return b, nil
			}
			in.Path = filepath.Clean(in.Path)
			if in.Path == "" || in.Path == "." {
				b, _ := json.Marshal(map[string]string{"error": "invalid path"})
				return b, nil
			}
			b, err := os.ReadFile(in.Path)
			if err != nil {
				em, _ := json.Marshal(map[string]string{"error": err.Error()})
				return em, nil
			}
			return json.Marshal(map[string]string{"content": string(b)})
		},
	}
}

// WriteFileTool returns a tool named "write_file".
func WriteFileTool() tools.Tool {
	return tools.Tool{
		Name:        "write_file",
		Description: "Write UTF-8 text to a file path (0644); creates parent directories if needed.",
		Parameters:  json.RawMessage(writeFileSchema),
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			_ = ctx
			var in struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				b, _ := json.Marshal(map[string]string{"error": err.Error()})
				return b, nil
			}
			in.Path = filepath.Clean(in.Path)
			if in.Path == "" || in.Path == "." {
				b, _ := json.Marshal(map[string]string{"error": "invalid path"})
				return b, nil
			}
			if dir := filepath.Dir(in.Path); dir != "." {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					em, _ := json.Marshal(map[string]string{"error": err.Error()})
					return em, nil
				}
			}
			if err := os.WriteFile(in.Path, []byte(in.Content), 0o644); err != nil {
				em, _ := json.Marshal(map[string]string{"error": err.Error()})
				return em, nil
			}
			return json.Marshal(map[string]any{"ok": true, "bytes": len(in.Content)})
		},
	}
}

// AllTools returns read_file and write_file (opt-in slice for agents).
func AllTools() []tools.Tool {
	return []tools.Tool{ReadFileTool(), WriteFileTool()}
}
