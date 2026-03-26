package crew

// Process selects task ordering (sequential, hierarchical, …).
type Process string

const (
	Sequential Process = "sequential"
	// Hierarchical runs every task with Crew.Manager (or the first Crew.Agents entry if Manager is nil):
	// the manager's system prompt is used and specialists are invoked via xagent_delegate_work, like CrewAI's manager flow.
	Hierarchical Process = "hierarchical"
	// Parallel runs tasks in dependency waves: tasks with no Context run together; a task whose Context lists
	// earlier tasks runs after those dependencies finish. Empty Context means no prior task output is injected
	// (unlike Sequential, where empty Context means “all prior outputs”). Provider.Gen must be safe for concurrent use.
	Parallel Process = "parallel"
)
