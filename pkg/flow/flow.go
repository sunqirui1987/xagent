// Package flow provides lightweight multi-step workflows for xagent.
package flow

import (
	"context"
	"encoding/json"
	"os"

	"github.com/sunqirui1987/xagent/pkg/events"
)

// Context carries shared state across steps.
type Context struct {
	Data map[string]any
}

// Step is one unit of work in a flow.
type Step func(ctx context.Context, fc *Context) error

// Flow is a sequence of steps; use StepIf for conditional branches.
type Flow struct {
	Name  string
	Steps []Step
	// Bus optional; emits flow.start, step.start, step.end, flow.end.
	Bus *events.Bus
}

// Run executes all steps in order.
func (f *Flow) Run(ctx context.Context, fc *Context) error {
	if fc == nil {
		fc = &Context{Data: map[string]any{}}
	}
	if fc.Data == nil {
		fc.Data = map[string]any{}
	}
	if f.Bus != nil {
		f.Bus.Emit(ctx, events.Event{Name: "flow.start", Data: f.Name})
	}
	for i, s := range f.Steps {
		if s == nil {
			continue
		}
		if f.Bus != nil {
			f.Bus.Emit(ctx, events.Event{Name: "step.start", Data: i})
		}
		if err := s(ctx, fc); err != nil {
			if f.Bus != nil {
				f.Bus.Emit(ctx, events.Event{Name: "flow.error", Data: err})
			}
			return err
		}
		if f.Bus != nil {
			f.Bus.Emit(ctx, events.Event{Name: "step.end", Data: i})
		}
	}
	if f.Bus != nil {
		f.Bus.Emit(ctx, events.Event{Name: "flow.end", Data: f.Name})
	}
	return nil
}

// SaveJSON writes fc.Data to a file (optional persistence without SQLite).
func (fc *Context) SaveJSON(path string) error {
	b, err := json.MarshalIndent(fc.Data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// LoadJSON replaces fc.Data from a file.
func (fc *Context) LoadJSON(path string) error {
	if fc.Data == nil {
		fc.Data = map[string]any{}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &fc.Data)
}

// StepIf runs thenStep when cond(fc) is true, otherwise elseStep. Nil steps are no-ops.
// If cond is nil, elseStep runs.
func StepIf(cond func(*Context) bool, thenStep, elseStep Step) Step {
	return func(ctx context.Context, fc *Context) error {
		if cond == nil {
			if elseStep != nil {
				return elseStep(ctx, fc)
			}
			return nil
		}
		if cond(fc) {
			if thenStep != nil {
				return thenStep(ctx, fc)
			}
			return nil
		}
		if elseStep != nil {
			return elseStep(ctx, fc)
		}
		return nil
	}
}

// StepCheckpoint persists fc.Data to path (via Context.SaveJSON).
func StepCheckpoint(path string) Step {
	return func(ctx context.Context, fc *Context) error {
		_ = ctx
		if fc == nil {
			return nil
		}
		return fc.SaveJSON(path)
	}
}
