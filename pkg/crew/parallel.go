package crew

import (
	"context"
	"fmt"
	"os"
	"sort"
	"sync"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/inputs"
	"github.com/sunqirui1987/xagent/pkg/llm"
	"github.com/sunqirui1987/xagent/pkg/tools"
)

func (c *Crew) kickoffParallel(ctx context.Context) (*CrewOutput, error) {
	if c.Manager != nil {
		return nil, fmt.Errorf("xagent: Parallel process cannot be used with Crew.Manager set")
	}
	if err := validateTaskContextOrder(c.Tasks); err != nil {
		return nil, err
	}
	levels, err := taskWaveLevels(c.Tasks)
	if err != nil {
		return nil, err
	}
	if c.toolSchemaSeen == nil {
		c.toolSchemaSeen = make(map[string]struct{})
	}
	merged, err := mergeTaskTools(c.Tasks)
	if err != nil {
		return nil, err
	}
	_, handler, err := tools.Register(c.Provider, merged, c.toolSchemaSeen)
	if err != nil {
		return nil, err
	}

	byLevel := make(map[int][]int)
	for i, lv := range levels {
		if i >= len(c.Tasks) || c.Tasks[i] == nil {
			continue
		}
		byLevel[lv] = append(byLevel[lv], i)
	}
	levelOrder := make([]int, 0, len(byLevel))
	for lv := range byLevel {
		levelOrder = append(levelOrder, lv)
	}
	sort.Ints(levelOrder)

	taskOut := make(map[*Task]string)
	var outMu sync.Mutex

	n := len(c.Tasks)
	taskOutSlice := make([]TaskOutput, n)
	hasOut := make([]bool, n)

	for _, lv := range levelOrder {
		indices := append([]int(nil), byLevel[lv]...)
		sort.Ints(indices)

		var wg sync.WaitGroup
		var runMu sync.Mutex
		var firstErr error

		for _, i := range indices {
			task := c.Tasks[i]
			if task == nil {
				continue
			}
			if task.Agent == nil {
				return nil, fmt.Errorf("xagent: task %d has nil Agent", i)
			}

			outMu.Lock()
			skip := task.ShouldRun != nil && !task.ShouldRun(taskOut)
			outMu.Unlock()
			if skip {
				to := TaskOutput{
					TaskDescription: task.Description,
					Raw:             "",
					AgentRole:       task.Agent.Role,
				}
				taskOutSlice[i] = to
				hasOut[i] = true
				outMu.Lock()
				taskOut[task] = ""
				outMu.Unlock()
				if err := c.rememberTaskOutput(ctx, i, ""); err != nil {
					c.emit(ctx, "task.error", err)
					runMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					runMu.Unlock()
					break
				}
				c.emit(ctx, "task.skip", task.Description)
				if c.verbose {
					fmt.Fprintf(os.Stderr, "[xagent] task %d skipped: %s\n", i+1, task.Description)
				}
				continue
			}

			wg.Add(1)
			go func(i int, task *Task) {
				defer wg.Done()
				if err := ctx.Err(); err != nil {
					runMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					runMu.Unlock()
					return
				}

				c.emit(ctx, "task.start", task.Description)
				if c.verbose {
					fmt.Fprintf(os.Stderr, "[xagent] task %d [%s]: %s\n", i+1, task.Agent.Role, task.Description)
				}
				toolNames := toolNamesForAgent(task.Agent)
				sys := task.Agent.systemPrompt()
				outMu.Lock()
				ctxStr := gatherContextForTask(task, taskOut, "")
				outMu.Unlock()
				user, uerr := c.userMessageForTask(ctx, task, ctxStr)
				if uerr != nil {
					c.emit(ctx, "task.error", uerr)
					runMu.Lock()
					if firstErr == nil {
						firstErr = uerr
					}
					runMu.Unlock()
					return
				}
				userMsg, uerr := inputs.BuildUserMessage(ctx, c.Provider, user, c.InputFiles, task.InputFiles)
				if uerr != nil {
					c.emit(ctx, "task.error", uerr)
					runMu.Lock()
					if firstErr == nil {
						firstErr = uerr
					}
					runMu.Unlock()
					return
				}
				history := []xai.MsgBuilder{userMsg}
				lc := c.loopForStep(sys, task.Agent)
				raw, runErr := llm.RunToolLoop(ctx, c.Provider, lc, history, toolNames, handler)
				if runErr != nil {
					c.emit(ctx, "task.error", runErr)
					runMu.Lock()
					if firstErr == nil {
						firstErr = runErr
					}
					runMu.Unlock()
					return
				}
				raw, runErr = applyGuardrailAndWriteFile(ctx, i, task, raw)
				if runErr != nil {
					c.emit(ctx, "task.error", runErr)
					runMu.Lock()
					if firstErr == nil {
						firstErr = runErr
					}
					runMu.Unlock()
					return
				}
				to := TaskOutput{
					TaskDescription: task.Description,
					Raw:             raw,
					AgentRole:       task.Agent.Role,
				}
				outMu.Lock()
				taskOut[task] = raw
				outMu.Unlock()
				taskOutSlice[i] = to
				hasOut[i] = true
				if memErr := c.rememberTaskOutput(ctx, i, raw); memErr != nil {
					c.emit(ctx, "task.error", memErr)
					runMu.Lock()
					if firstErr == nil {
						firstErr = memErr
					}
					runMu.Unlock()
					return
				}
				c.emit(ctx, "task.end", to)
				if c.verbose {
					fmt.Fprintf(os.Stderr, "[xagent] done: %s\n", truncate(raw, 120))
				}
			}(i, task)
		}
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	var out CrewOutput
	for i, task := range c.Tasks {
		if task == nil {
			continue
		}
		if !hasOut[i] {
			return nil, fmt.Errorf("xagent: internal error: task %d missing output", i)
		}
		out.Tasks = append(out.Tasks, taskOutSlice[i])
	}
	return &out, nil
}

// taskWaveLevels assigns each task index a wave number: 0 for no Context deps,
// else 1+max(wave(dep)). Nil tasks get 0 (ignored by scheduler).
func taskWaveLevels(tasks []*Task) ([]int, error) {
	index := make(map[*Task]int)
	for i, t := range tasks {
		if t != nil {
			index[t] = i
		}
	}
	levels := make([]int, len(tasks))
	for i, t := range tasks {
		if t == nil {
			levels[i] = 0
			continue
		}
		if len(t.Context) == 0 {
			levels[i] = 0
			continue
		}
		lvl := 0
		for _, dep := range t.Context {
			if dep == nil {
				continue
			}
			di, ok := index[dep]
			if !ok {
				return nil, fmt.Errorf("xagent: task %d context references a task not in this crew", i)
			}
			if v := levels[di] + 1; v > lvl {
				lvl = v
			}
		}
		levels[i] = lvl
	}
	return levels, nil
}
