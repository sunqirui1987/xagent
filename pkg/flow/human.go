package flow

import (
	"context"
	"strings"
)

// StepHumanInput reads one line (via readLine, e.g. bufio.Reader.ReadString) into fc.Data[key].
func StepHumanInput(key string, readLine func() (string, error)) Step {
	return func(ctx context.Context, fc *Context) error {
		_ = ctx
		if fc == nil {
			return nil
		}
		if fc.Data == nil {
			fc.Data = map[string]any{}
		}
		line, err := readLine()
		if err != nil {
			return err
		}
		fc.Data[key] = strings.TrimSpace(line)
		return nil
	}
}
