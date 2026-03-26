package crew

import (
	"testing"

	"github.com/sunqirui1987/xagent/pkg/tools"
)

func TestMergeTaskTools_duplicateNameRejectedWhenDescriptionsDiffer(t *testing.T) {
	t.Parallel()
	t1 := tools.Tool{Name: "same", Description: "A"}
	t2 := tools.Tool{Name: "same", Description: "B"}
	a := &Agent{Tools: []tools.Tool{t1}}
	b := &Agent{Tools: []tools.Tool{t2}}
	_, err := mergeTaskTools([]*Task{{Agent: a}, {Agent: b}})
	if err == nil {
		t.Fatal("expected duplicate tool error")
	}
}

func TestMergeTaskTools_duplicateNameRejectedWhenDescriptionsMatch(t *testing.T) {
	t.Parallel()
	t1 := tools.Tool{Name: "same", Description: "shared"}
	t2 := tools.Tool{Name: "same", Description: "shared"}
	a := &Agent{Tools: []tools.Tool{t1}}
	b := &Agent{Tools: []tools.Tool{t2}}
	_, err := mergeTaskTools([]*Task{{Agent: a}, {Agent: b}})
	if err == nil {
		t.Fatal("expected duplicate tool error")
	}
}
