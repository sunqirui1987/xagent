package crew

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

const delegateWorkToolName = "xagent_delegate_work"

type delegateWorkConfig struct {
	FixedRole string
	FixedTask string
	CrewFiles []inputs.FileInput
	TaskFiles []inputs.FileInput
}

// delegationPeers returns agents the executor may delegate to for this task.
// Sequential mode: all roster agents except the executor (CoworkAI-style).
// Hierarchical mode: only the task's assigned specialist (manager delegates per-task).
func delegationPeers(hierarchical bool, roster []*Agent, executor *Agent, task *Task) []*Agent {
	if task == nil || executor == nil {
		return nil
	}
	if hierarchical {
		specialist := task.Agent
		if specialist == nil || specialist == executor {
			return nil
		}
		return []*Agent{specialist}
	}
	var peers []*Agent
	for _, a := range roster {
		if a != nil && a != executor {
			peers = append(peers, a)
		}
	}
	return peers
}

func wantsDelegation(hierarchical bool, executor *Agent, peers []*Agent) bool {
	if len(peers) == 0 {
		return false
	}
	if hierarchical {
		return true
	}
	return executor != nil && executor.AllowDelegation
}

func newDelegateWorkTool(
	c *Crew,
	handlerPtr *llm.ToolHandler,
	peers []*Agent,
	cfg delegateWorkConfig,
) tools.Tool {
	roles := make([]string, 0, len(peers))
	for _, p := range peers {
		if p != nil && p.Role != "" {
			roles = append(roles, p.Role)
		}
	}
	fixedRole := strings.TrimSpace(cfg.FixedRole)
	fixedTask := strings.TrimSpace(cfg.FixedTask)
	fixedTarget := fixedRole != "" && fixedTask != ""

	desc := fmt.Sprintf(
		"Delegate a sub-task to a coworker agent (runs a nested LLM+tools step as that agent). "+
			"coworker_role must match one of: %s",
		strings.Join(roles, ", "),
	)
	params := delegateWorkParametersJSON(roles)
	if fixedTarget {
		desc = fmt.Sprintf(
			"Delegate the current task to coworker %q. The assigned role and full task instructions are already bound to this tool; "+
				"use context only for optional extra guidance.",
			fixedRole,
		)
		params = delegateWorkFixedParametersJSON()
	}
	return tools.Tool{
		Name:        delegateWorkToolName,
		Description: desc,
		Parameters:  params,
		Run: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var in struct {
				CoworkerRole string `json:"coworker_role"`
				Task         string `json:"task"`
				Context      string `json:"context"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				em, _ := json.Marshal(map[string]string{"error": err.Error()})
				return em, nil
			}
			target := findAgentByRole(peers, in.CoworkerRole)
			user := strings.TrimSpace(in.Task)
			if fixedTarget {
				target = findAgentByRole(peers, fixedRole)
				user = fixedTask
			} else if target == nil {
				em, _ := json.Marshal(map[string]string{
					"error": fmt.Sprintf("unknown coworker_role %q", in.CoworkerRole),
				})
				return em, nil
			}
			h := *handlerPtr
			if h == nil {
				em, _ := json.Marshal(map[string]string{"error": "internal: tool handler not ready"})
				return em, nil
			}
			if target == nil {
				em, _ := json.Marshal(map[string]string{"error": "internal: delegation target not found"})
				return em, nil
			}
			delegatedSystem := target.systemPrompt() +
				"\nYou are handling a delegated sub-task from another agent, not chatting with the end user directly.\n" +
				"Treat the provided task text and context as the source of truth.\n" +
				"If specific values are already present, use them directly instead of asking for them again.\n" +
				"Only ask for extra information when the instructions truly omit a required value.\n"
			lc := c.loopForStep(delegatedSystem, target)
			if extra := strings.TrimSpace(in.Context); extra != "" {
				if user != "" {
					user += "\n\nManager notes:\n" + extra
				} else {
					user = extra
				}
			}
			if user == "" {
				em, _ := json.Marshal(map[string]string{"error": "delegate task is empty"})
				return em, nil
			}
			if c.Knowledge != nil {
				ksec, kerr := c.knowledgeSectionForQuery(ctx, user)
				if kerr != nil {
					em, _ := json.Marshal(map[string]string{"error": kerr.Error()})
					return em, nil
				}
				if ksec != "" {
					user = ksec + "\n\n" + user
				}
			}
			userMsg, buildErr := inputs.BuildUserMessage(ctx, c.Provider, user, cfg.CrewFiles, cfg.TaskFiles)
			if buildErr != nil {
				em, _ := json.Marshal(map[string]string{"error": buildErr.Error()})
				return em, nil
			}
			hist := []xai.MsgBuilder{userMsg}
			names := toolNamesForAgent(target)
			raw, err := llm.RunToolLoop(ctx, c.Provider, lc, hist, names, h)
			if err != nil {
				em, _ := json.Marshal(map[string]string{"error": err.Error()})
				return em, nil
			}
			return json.Marshal(map[string]string{"result": raw})
		},
	}
}

func delegateWorkParametersJSON(roles []string) json.RawMessage {
	props := map[string]any{
		"task":    map[string]any{"type": "string", "description": "Sub-task instruction for the coworker."},
		"context": map[string]any{"type": "string", "description": "Optional extra context for the coworker."},
	}
	if len(roles) > 0 {
		props["coworker_role"] = map[string]any{
			"type": "string", "enum": roles, "description": "Role name of the agent to delegate to.",
		}
	} else {
		props["coworker_role"] = map[string]any{
			"type": "string", "description": "Role name of the agent to delegate to.",
		}
	}
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           props,
		"required":             []string{"coworker_role", "task"},
	}
	b, err := json.Marshal(schema)
	if err != nil {
		return nil
	}
	return b
}

func delegateWorkFixedParametersJSON() json.RawMessage {
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"context": map[string]any{
				"type":        "string",
				"description": "Optional extra guidance for the delegated coworker. The full task is already attached.",
			},
		},
	}
	b, err := json.Marshal(schema)
	if err != nil {
		return nil
	}
	return b
}
