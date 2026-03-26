package crew

import (
	"strings"
	"testing"
)

func TestValidateTaskContextOrder_ok(t *testing.T) {
	t.Parallel()
	a := &Task{Description: "a"}
	b := &Task{Description: "b", Context: []*Task{a}}
	c := &Task{Description: "c", Context: []*Task{a, b}}
	err := validateTaskContextOrder([]*Task{a, b, c})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateTaskContextOrder_selfRef(t *testing.T) {
	t.Parallel()
	a := &Task{Description: "a"}
	a.Context = []*Task{a}
	err := validateTaskContextOrder([]*Task{a})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateTaskContextOrder_unknownTask(t *testing.T) {
	t.Parallel()
	orphan := &Task{Description: "orphan"}
	b := &Task{Description: "b", Context: []*Task{orphan} /* not in crew */}
	err := validateTaskContextOrder([]*Task{b})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGatherContextForTask_explicitDeps(t *testing.T) {
	t.Parallel()
	d1 := &Task{Description: "d1"}
	d2 := &Task{Description: "d2"}
	cur := &Task{Description: "cur", Context: []*Task{d2, d1}}
	out := map[*Task]string{
		d1: "one",
		d2: "two",
	}
	got := gatherContextForTask(cur, out, "FALLBACK_SHOULD_NOT_APPEAR")
	if strings.Contains(got, "FALLBACK") {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(got, "d2") || !strings.Contains(got, "two") {
		t.Fatalf("missing d2: %q", got)
	}
	if !strings.Contains(got, "d1") || !strings.Contains(got, "one") {
		t.Fatalf("missing d1: %q", got)
	}
	// Order: d2 before d1 in Context slice
	if strings.Index(got, "two") > strings.Index(got, "one") {
		t.Fatalf("order: %q", got)
	}
}

func TestGatherContextForTask_defaultAllPrior(t *testing.T) {
	t.Parallel()
	cur := &Task{Description: "cur"}
	got := gatherContextForTask(cur, nil, "ALL_PRIOR")
	if got != "ALL_PRIOR" {
		t.Fatalf("got %q", got)
	}
}
