package crew

import (
	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/skills"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

// Agent is a role-playing worker in the xagent runtime.
type Agent struct {
	Role            string
	Goal            string
	Backstory       string
	AllowDelegation bool
	Tools           []tools.Tool
	// Skills inject SKILL.md-style bodies into the system prompt (see pkg/skills).
	Skills []skills.Skill
	// Model, if non-nil and non-empty, overrides Crew.Model for this agent's LLM calls.
	Model *xai.Model
	// Temperature, if non-nil, overrides LoopConfig temperature for this agent.
	Temperature *float64
	// MaxToolRounds, if non-nil and positive, overrides LoopConfig.MaxToolRounds for this agent.
	MaxToolRounds *int
}

func (a *Agent) systemPrompt() string {
	if a == nil {
		return ""
	}
	s := "You are " + a.Role + ".\n"
	if a.Goal != "" {
		s += "Goal: " + a.Goal + "\n"
	}
	if a.Backstory != "" {
		s += "Backstory: " + a.Backstory + "\n"
	}
	if a.AllowDelegation {
		s += "You may delegate sub-work to other agents when it improves quality or efficiency.\n"
	}
	s += skills.PromptSection(a.Skills)
	return s
}
