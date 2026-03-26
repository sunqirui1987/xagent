package crew

import (
	"fmt"

	"github.com/sunqirui1987/xagent/pkg/tools"
)

func mergeTaskTools(tasks []*Task) ([]tools.Tool, error) {
	byName := make(map[string]tools.Tool)
	for i, t := range tasks {
		if t == nil || t.Agent == nil {
			continue
		}
		for _, tool := range t.Agent.Tools {
			if tool.Name == "" {
				return nil, fmt.Errorf("xagent: task %d has tool with empty name", i)
			}
			if _, ok := byName[tool.Name]; ok {
				return nil, fmt.Errorf("xagent: duplicate tool name %q across crew tasks; rename or namespace the tool", tool.Name)
			}
			byName[tool.Name] = tool
		}
	}
	out := make([]tools.Tool, 0, len(byName))
	for _, t := range byName {
		out = append(out, t)
	}
	return out, nil
}

func toolNamesForAgent(a *Agent) []string {
	if a == nil {
		return nil
	}
	s := make([]string, 0, len(a.Tools))
	for _, t := range a.Tools {
		s = append(s, t.Name)
	}
	return s
}
