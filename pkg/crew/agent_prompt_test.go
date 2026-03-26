package crew

import (
	"strings"
	"testing"

	"github.com/sunqirui1987/xagent/pkg/skills"
)

func TestAgentSystemPromptIncludesSkillSection(t *testing.T) {
	t.Parallel()
	a := &Agent{
		Role: "Writer",
		Skills: []skills.Skill{
			{Name: "demo", Description: "short", Body: "Use plain sentences."},
		},
	}
	s := a.systemPrompt()
	if !strings.Contains(s, "## Skill: demo") {
		t.Fatalf("expected skill header in prompt:\n%s", s)
	}
	if !strings.Contains(s, "Use plain sentences.") {
		t.Fatalf("expected skill body in prompt:\n%s", s)
	}
}
