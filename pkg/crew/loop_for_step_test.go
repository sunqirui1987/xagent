package crew

import (
	"testing"

	xai "github.com/goplus/xai/spec"

	"github.com/sunqirui1987/xagent/pkg/llm"
)

func TestLoopForStep_AgentOverrides(t *testing.T) {
	t.Parallel()
	alt := xai.Model("alt-model")
	temp := 0.31
	mtr := 99
	c := &Crew{
		Model: "base-model",
		Loop:  llm.LoopConfig{MaxToolRounds: 3},
	}
	a := &Agent{Model: &alt, Temperature: &temp, MaxToolRounds: &mtr}
	lc := c.loopForStep("sys", a)
	if lc.Model != alt {
		t.Fatalf("Model: got %q want %q", lc.Model, alt)
	}
	if !lc.HasTemperature || lc.Temperature != 0.31 {
		t.Fatalf("Temperature: %+v", lc)
	}
	if lc.MaxToolRounds != 99 {
		t.Fatalf("MaxToolRounds: %d", lc.MaxToolRounds)
	}
}
