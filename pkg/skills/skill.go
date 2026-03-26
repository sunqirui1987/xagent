// Package skills loads filesystem skill packs (SKILL.md with YAML frontmatter), aligned with common agent skill layouts.
package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Skill is activated content injected into an agent system prompt.
type Skill struct {
	Name        string
	Description string
	Body        string
}

// ParseSKILLMarkdown parses SKILL.md text: optional YAML frontmatter between --- fences, then markdown body.
func ParseSKILLMarkdown(raw string) (Skill, error) {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "---") {
		return Skill{Body: s}, nil
	}
	// drop first ---
	rest := strings.TrimPrefix(s, "---")
	rest = strings.TrimPrefix(rest, "\n")
	rest = strings.TrimPrefix(rest, "\r\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return Skill{}, fmt.Errorf("skills: missing closing frontmatter ---")
	}
	fm := strings.TrimSpace(rest[:end])
	body := strings.TrimSpace(rest[end+len("\n---"):])
	body = strings.TrimLeft(body, "\r\n")

	var sk Skill
	for _, line := range strings.Split(fm, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			key := strings.TrimSpace(k)
			val := strings.TrimSpace(v)
			val = strings.Trim(val, `"'`)
			switch key {
			case "name":
				sk.Name = val
			case "description":
				sk.Description = val
			}
		}
	}
	sk.Body = body
	return sk, nil
}

// DiscoverTree scans immediate subdirectories of root for child/SKILL.md (one skill per folder).
func DiscoverTree(root string) ([]Skill, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dirName := e.Name()
		p := filepath.Join(root, dirName, "SKILL.md")
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			continue
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		sk, err := ParseSKILLMarkdown(string(raw))
		if err != nil {
			return nil, fmt.Errorf("skills: %s: %w", p, err)
		}
		if sk.Name == "" {
			sk.Name = dirName
		}
		out = append(out, sk)
	}
	return out, nil
}

// PromptSection returns markdown to append after the base system prompt.
func PromptSection(sk []Skill) string {
	if len(sk) == 0 {
		return ""
	}
	var b strings.Builder
	for _, s := range sk {
		b.WriteString("\n\n## Skill: ")
		b.WriteString(s.Name)
		b.WriteString("\n")
		if s.Description != "" {
			b.WriteString("_")
			b.WriteString(s.Description)
			b.WriteString("_\n\n")
		}
		b.WriteString(strings.TrimSpace(s.Body))
		b.WriteString("\n")
	}
	return b.String()
}
