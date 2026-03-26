package skills

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseSKILLMarkdown_NoFrontmatter(t *testing.T) {
	t.Parallel()

	got, err := ParseSKILLMarkdown("\n\n# Heading\nUse this skill carefully.\n\n")
	if err != nil {
		t.Fatalf("ParseSKILLMarkdown() error = %v", err)
	}
	if got.Name != "" {
		t.Fatalf("ParseSKILLMarkdown() name = %q, want empty", got.Name)
	}
	if got.Description != "" {
		t.Fatalf("ParseSKILLMarkdown() description = %q, want empty", got.Description)
	}
	if got.Body != "# Heading\nUse this skill carefully." {
		t.Fatalf("ParseSKILLMarkdown() body = %q", got.Body)
	}
}

func TestParseSKILLMarkdown_WithFrontmatterAndBOM(t *testing.T) {
	t.Parallel()

	raw := "\uFEFF---\r\nname: \"writer\"\r\ndescription: 'Helps write clear copy'\r\n# ignored comment\r\n---\r\n\r\nUse short sentences.\r\n"
	got, err := ParseSKILLMarkdown(raw)
	if err != nil {
		t.Fatalf("ParseSKILLMarkdown() error = %v", err)
	}
	if got.Name != "writer" {
		t.Fatalf("ParseSKILLMarkdown() name = %q, want %q", got.Name, "writer")
	}
	if got.Description != "Helps write clear copy" {
		t.Fatalf("ParseSKILLMarkdown() description = %q", got.Description)
	}
	if got.Body != "Use short sentences." {
		t.Fatalf("ParseSKILLMarkdown() body = %q", got.Body)
	}
}

func TestParseSKILLMarkdown_MissingClosingFrontmatter(t *testing.T) {
	t.Parallel()

	_, err := ParseSKILLMarkdown("---\nname: writer\nbody without closing fence")
	if err == nil {
		t.Fatal("ParseSKILLMarkdown() error = nil, want non-nil")
	}
	if err.Error() != "skills: missing closing frontmatter ---" {
		t.Fatalf("ParseSKILLMarkdown() error = %q", err)
	}
}

func TestDiscoverTree(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "alpha", "SKILL.md"), "---\ndescription: First skill\n---\nAlpha body")
	mustWriteFile(t, filepath.Join(root, "beta", "SKILL.md"), "---\nname: custom-beta\ndescription: Second skill\n---\nBeta body")
	mustWriteFile(t, filepath.Join(root, "notes.txt"), "not a skill")
	if err := os.Mkdir(filepath.Join(root, "gamma"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	got, err := DiscoverTree(root)
	if err != nil {
		t.Fatalf("DiscoverTree() error = %v", err)
	}

	want := []Skill{
		{Name: "alpha", Description: "First skill", Body: "Alpha body"},
		{Name: "custom-beta", Description: "Second skill", Body: "Beta body"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTree() = %#v, want %#v", got, want)
	}
}

func TestPromptSection(t *testing.T) {
	t.Parallel()

	if got := PromptSection(nil); got != "" {
		t.Fatalf("PromptSection(nil) = %q, want empty", got)
	}

	got := PromptSection([]Skill{
		{Name: "alpha", Description: "First helper", Body: "Line 1\nLine 2"},
		{Name: "beta", Body: "Body only"},
	})
	want := "\n\n## Skill: alpha\n_First helper_\n\nLine 1\nLine 2\n\n\n## Skill: beta\nBody only\n"
	if got != want {
		t.Fatalf("PromptSection() = %q, want %q", got, want)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}
