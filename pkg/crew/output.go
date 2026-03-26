package crew

// TaskOutput is one task's completion.
type TaskOutput struct {
	TaskDescription string
	Raw             string
	AgentRole       string
}

// CrewOutput aggregates all task outputs from a Kickoff run.
type CrewOutput struct {
	Tasks []TaskOutput
}

// Raw concatenates task outputs for downstream use.
func (o *CrewOutput) Raw() string {
	var s string
	for i, t := range o.Tasks {
		if i > 0 {
			s += "\n\n---\n\n"
		}
		s += t.Raw
	}
	return s
}
