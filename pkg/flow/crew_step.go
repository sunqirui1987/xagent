package flow

import (
	"context"

	"github.com/sunqirui1987/xagent/pkg/crew"
)

// StepCrew returns a Step that runs a Crew and stores *crew.CrewOutput under outKey in Context.Data (overwrites if present).
func StepCrew(c *crew.Crew, outKey string) Step {
	return func(ctx context.Context, fc *Context) error {
		if fc.Data == nil {
			fc.Data = map[string]any{}
		}
		out, err := c.Kickoff(ctx)
		if err != nil {
			return err
		}
		fc.Data[outKey] = out
		return nil
	}
}
