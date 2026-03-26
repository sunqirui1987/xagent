package crew

import (
	"context"
	"fmt"
	"os"
	"strings"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/events"
	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/knowledge"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/memory"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

// Crew orchestrates agents and tasks (xagent core runtime).
type Crew struct {
	Agents []*Agent
	// Manager is the crew lead when Process is Hierarchical: that agent's system prompt drives every task
	// (specialists are reached via xagent_delegate_work, typically to task.Agent).
	// If nil and Hierarchical is set, the first entry in Agents is used.
	Manager  *Agent
	Tasks    []*Task
	Process  Process
	Provider llm.Provider
	Model    xai.Model
	// Loop carries model defaults and optional LoopCallbacks for each RunToolLoop
	// (tasks, parallel workers, and nested delegation all copy this config via loopForStep).
	// Forward fine-grained tool/text events to an events.Bus with events.LLMCallbacksForBus.
	Loop llm.LoopConfig

	Bus    *events.Bus
	Memory memory.Store
	// Knowledge optional RAG / retrieval injected into each task user message (and nested delegation).
	Knowledge knowledge.Retriever
	// KnowledgeRetrieveLimit caps chunks per retrieval; zero defaults to 8.
	KnowledgeRetrieveLimit int
	// InputFiles multimodal attachments prepended to every task user message (after text), crewai-files-style.
	InputFiles []inputs.FileInput

	// toolSchemaSeen tracks tool names already defined on Provider for this crew;
	// used so multi-task Kickoff can call tools.Register repeatedly without ToolDef panics.
	toolSchemaSeen map[string]struct{}
	verbose        bool
}

// Verbose enables console-style logging via task.start / task.end events.
func (c *Crew) Verbose(v bool) *Crew {
	c.verbose = v
	return c
}

// Kickoff runs all tasks in process order and returns aggregated output.
func (c *Crew) Kickoff(ctx context.Context) (*CrewOutput, error) {
	if c.Provider == nil {
		return nil, fmt.Errorf("xagent: Provider is nil")
	}
	if c.Model == "" {
		return nil, fmt.Errorf("xagent: Model is empty")
	}
	switch c.Process {
	case "", Sequential:
		return c.kickoffTasks(ctx, nil)
	case Hierarchical:
		return c.kickoffHierarchical(ctx)
	case Parallel:
		return c.kickoffParallel(ctx)
	default:
		return nil, fmt.Errorf("xagent: unknown Process %q", c.Process)
	}
}

func (c *Crew) emit(ctx context.Context, name string, data any) {
	if c.Bus == nil {
		return
	}
	c.Bus.Emit(ctx, events.Event{Name: name, Data: data})
}

func (c *Crew) kickoffHierarchical(ctx context.Context) (*CrewOutput, error) {
	var manager *Agent
	switch {
	case c.Manager != nil:
		manager = c.Manager
	case len(c.Agents) > 0:
		manager = c.Agents[0]
	default:
		return c.kickoffTasks(ctx, nil)
	}
	return c.kickoffTasks(ctx, manager)
}

// kickoffTasks runs tasks in order. When manager is non-nil, Process is treated as hierarchical:
// each step uses the manager's system prompt and may delegate to task.Agent via xagent_delegate_work.
func (c *Crew) kickoffTasks(ctx context.Context, manager *Agent) (*CrewOutput, error) {
	hierarchical := manager != nil
	if err := validateTaskContextOrder(c.Tasks); err != nil {
		return nil, err
	}
	if c.toolSchemaSeen == nil {
		c.toolSchemaSeen = make(map[string]struct{})
	}
	roster := agentsRoster(c)
	var out CrewOutput
	var contextSB strings.Builder
	taskOut := make(map[*Task]string)
	for i, task := range c.Tasks {
		if task == nil {
			continue
		}
		if task.Agent == nil {
			return nil, fmt.Errorf("xagent: task %d has nil Agent", i)
		}
		executor := task.Agent
		if hierarchical {
			executor = manager
		}
		peers := delegationPeers(hierarchical, roster, executor, task)
		wantDeleg := wantsDelegation(hierarchical, executor, peers)

		skip := task.ShouldRun != nil && !task.ShouldRun(taskOut)
		if skip {
			agentRole := task.Agent.Role
			if hierarchical {
				agentRole = task.Agent.Role + " (via " + executor.Role + ")"
			}
			to := TaskOutput{
				TaskDescription: task.Description,
				Raw:             "",
				AgentRole:       agentRole,
			}
			out.Tasks = append(out.Tasks, to)
			if contextSB.Len() > 0 {
				contextSB.WriteString("\n\n")
			}
			contextSB.WriteString("Task: ")
			contextSB.WriteString(task.Description)
			contextSB.WriteString("\nResult: ")
			taskOut[task] = ""
			if err := c.rememberTaskOutput(ctx, i, ""); err != nil {
				c.emit(ctx, "task.error", err)
				return nil, err
			}
			c.emit(ctx, "task.skip", task.Description)
			if c.verbose {
				fmt.Fprintf(os.Stderr, "[xagent] task %d skipped: %s\n", i+1, task.Description)
			}
			continue
		}

		c.emit(ctx, "task.start", task.Description)
		if c.verbose {
			who := executor.Role
			if hierarchical {
				who = executor.Role + " (manager)"
			}
			fmt.Fprintf(os.Stderr, "[xagent] task %d [%s]: %s\n", i+1, who, task.Description)
		}
		ctxStr := gatherContextForTask(task, taskOut, contextSB.String())
		user, err := c.userMessageForTask(ctx, task, ctxStr)
		if err != nil {
			return nil, err
		}
		merged, err := mergeTaskTools(c.Tasks)
		if err != nil {
			return nil, err
		}
		var handler llm.ToolHandler
		if wantDeleg {
			cfg := delegateWorkConfig{}
			if hierarchical {
				cfg.FixedRole = task.Agent.Role
				cfg.FixedTask = buildUserMessage(task, ctxStr)
			}
			merged = append(merged, newDelegateWorkTool(c, &handler, peers, cfg))
		}
		_, handler, err = tools.Register(c.Provider, merged, c.toolSchemaSeen)
		if err != nil {
			return nil, err
		}
		toolNames := toolNamesForAgent(executor)
		if wantDeleg {
			toolNames = append(toolNames, delegateWorkToolName)
		}
		sys := executor.systemPrompt()
		if hierarchical {
			sys += "\nYou coordinate the crew: assign detailed work to specialists using " + delegateWorkToolName +
				" when a task is assigned to another role.\n" +
				"For this step, the assigned specialist is " + task.Agent.Role + ".\n" +
				"In hierarchical mode, the delegation tool already carries the full task instructions and target role.\n" +
				"Do not rewrite or omit concrete names, numbers, or constraints; use the tool's context field only for optional extra guidance.\n" +
				"Do not ask the specialist to ask the user for information that is already present in the task.\n"
		}
		userMsg, err := inputs.BuildUserMessage(ctx, c.Provider, user, c.InputFiles, task.InputFiles)
		if err != nil {
			return nil, err
		}
		history := []xai.MsgBuilder{userMsg}
		lc := c.loopForStep(sys, executor)
		raw, err := llm.RunToolLoop(ctx, c.Provider, lc, history, toolNames, handler)
		if err != nil {
			c.emit(ctx, "task.error", err)
			return nil, err
		}
		raw, err = applyGuardrailAndWriteFile(ctx, i, task, raw)
		if err != nil {
			c.emit(ctx, "task.error", err)
			return nil, err
		}
		agentRole := task.Agent.Role
		if hierarchical {
			agentRole = task.Agent.Role + " (via " + executor.Role + ")"
		}
		to := TaskOutput{
			TaskDescription: task.Description,
			Raw:             raw,
			AgentRole:       agentRole,
		}
		out.Tasks = append(out.Tasks, to)
		if contextSB.Len() > 0 {
			contextSB.WriteString("\n\n")
		}
		contextSB.WriteString("Task: ")
		contextSB.WriteString(task.Description)
		contextSB.WriteString("\nResult: ")
		contextSB.WriteString(raw)
		taskOut[task] = raw
		if err := c.rememberTaskOutput(ctx, i, raw); err != nil {
			c.emit(ctx, "task.error", err)
			return nil, err
		}
		c.emit(ctx, "task.end", to)
		if c.verbose {
			fmt.Fprintf(os.Stderr, "[xagent] done: %s\n", truncate(raw, 120))
		}
	}
	return &out, nil
}

func (c *Crew) rememberTaskOutput(ctx context.Context, taskIndex int, raw string) error {
	if c == nil || c.Memory == nil {
		return nil
	}
	if err := c.Memory.Put(ctx, fmt.Sprintf("task_%d", taskIndex), raw); err != nil {
		return fmt.Errorf("xagent: task %d memory put: %w", taskIndex, err)
	}
	return nil
}

func (c *Crew) loopForStep(system string, agent *Agent) llm.LoopConfig {
	lc := c.Loop
	lc.Model = c.Model
	lc.System = system
	lc.AgentDisplayName = ""
	if agent != nil && agent.Role != "" {
		lc.AgentDisplayName = agent.Role
	}
	if agent != nil {
		if agent.Model != nil && *agent.Model != "" {
			lc.Model = *agent.Model
		}
		if agent.Temperature != nil {
			lc.Temperature = *agent.Temperature
			lc.HasTemperature = true
		}
		if agent.MaxToolRounds != nil && *agent.MaxToolRounds > 0 {
			lc.MaxToolRounds = *agent.MaxToolRounds
		}
	}
	return lc
}

func applyGuardrailAndWriteFile(ctx context.Context, taskIndex int, task *Task, raw string) (string, error) {
	if task != nil && task.Guardrail != nil {
		var err error
		raw, err = task.Guardrail(ctx, raw)
		if err != nil {
			return "", fmt.Errorf("xagent: task %d guardrail: %w", taskIndex, err)
		}
	}
	if task != nil && task.OutputPath != "" {
		if err := os.WriteFile(task.OutputPath, []byte(raw), 0o644); err != nil {
			return "", fmt.Errorf("xagent: task %d write output: %w", taskIndex, err)
		}
	}
	return raw, nil
}

func validateTaskContextOrder(tasks []*Task) error {
	index := make(map[*Task]int)
	for i, t := range tasks {
		if t != nil {
			index[t] = i
		}
	}
	for i, t := range tasks {
		if t == nil {
			continue
		}
		for _, dep := range t.Context {
			if dep == nil {
				continue
			}
			di, ok := index[dep]
			if !ok {
				return fmt.Errorf("xagent: task context references a task not in this crew")
			}
			if di >= i {
				return fmt.Errorf("xagent: task %d context must reference only earlier tasks (got index %d)", i, di)
			}
		}
	}
	return nil
}

// gatherContextForTask returns the "prior tasks" block for the user message.
// If t.Context is non-empty, only those tasks' outputs are included (in order).
// Otherwise allPrior (full sequential history) is used.
func gatherContextForTask(t *Task, outputs map[*Task]string, allPrior string) string {
	if t == nil || len(t.Context) == 0 {
		return allPrior
	}
	var b strings.Builder
	for _, dep := range t.Context {
		if dep == nil {
			continue
		}
		out, ok := outputs[dep]
		if !ok {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("Task: ")
		b.WriteString(dep.Description)
		b.WriteString("\nResult: ")
		b.WriteString(out)
	}
	return b.String()
}

func buildUserMessage(t *Task, prior string) string {
	var b strings.Builder
	b.WriteString(t.Description)
	if t.ExpectedOutput != "" {
		b.WriteString("\n\nExpected output:\n")
		b.WriteString(t.ExpectedOutput)
	}
	if prior != "" {
		b.WriteString("\n\nContext from previous tasks:\n")
		b.WriteString(prior)
	}
	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
