package crew

import (
	"strings"
)

// agentsRoster returns unique non-nil agents from Crew.Agents and each task's Agent.
func agentsRoster(c *Crew) []*Agent {
	if c == nil {
		return nil
	}
	seen := make(map[*Agent]struct{})
	var out []*Agent
	add := func(a *Agent) {
		if a == nil {
			return
		}
		if _, ok := seen[a]; ok {
			return
		}
		seen[a] = struct{}{}
		out = append(out, a)
	}
	for _, a := range c.Agents {
		add(a)
	}
	for _, t := range c.Tasks {
		if t != nil {
			add(t.Agent)
		}
	}
	return out
}

func findAgentByRole(candidates []*Agent, role string) *Agent {
	want := strings.TrimSpace(role)
	if want == "" {
		return nil
	}
	for _, a := range candidates {
		if a == nil {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(a.Role), want) {
			return a
		}
	}
	return nil
}
