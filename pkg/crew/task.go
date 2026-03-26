package crew

import (
	"context"

	"github.com/sunqirui1987/xagent/pkg/inputs"
)

// Task is a unit of work assigned to an agent.
type Task struct {
	Description    string
	ExpectedOutput string
	Agent          *Agent
	// InputFiles optional multimodal inputs for this task only (merged after Crew.InputFiles).
	InputFiles []inputs.FileInput
	// Context lists earlier tasks whose outputs are injected into this task's user message.
	// When empty under Sequential or Hierarchical, all prior tasks' outputs are included.
	// When empty under Parallel, no prior outputs are injected (each independent task is isolated).
	Context []*Task
	// ShouldRun, if non-nil, is called before the task runs. If it returns false, the task is skipped:
	// no LLM call; TaskOutput.Raw is empty and prior-output aggregation still records the task with an empty result.
	ShouldRun func(outputs map[*Task]string) bool
	// OutputPath, if non-empty, writes the final task text (after Guardrail) to this path on success.
	OutputPath string
	// Guardrail, if non-nil, runs on the model output before recording and optional OutputPath write.
	// If it returns an error, Kickoff fails for the whole crew run.
	Guardrail func(ctx context.Context, raw string) (string, error)
}
