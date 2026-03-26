package crew

import "testing"

func TestDelegationPeers_sequentialExcludesExecutor(t *testing.T) {
	t.Parallel()
	a := &Agent{Role: "A"}
	b := &Agent{Role: "B"}
	roster := []*Agent{a, b}
	task := &Task{Agent: a}
	got := delegationPeers(false, roster, a, task)
	if len(got) != 1 || got[0] != b {
		t.Fatalf("got %#v", got)
	}
}

func TestDelegationPeers_hierarchicalOnlySpecialist(t *testing.T) {
	t.Parallel()
	m := &Agent{Role: "Manager"}
	s := &Agent{Role: "Specialist"}
	roster := []*Agent{m, s}
	task := &Task{Agent: s}
	got := delegationPeers(true, roster, m, task)
	if len(got) != 1 || got[0] != s {
		t.Fatalf("got %#v", got)
	}
}

func TestWantsDelegation_hierarchicalIgnoresAllowFlag(t *testing.T) {
	t.Parallel()
	e := &Agent{Role: "M", AllowDelegation: false}
	s := &Agent{Role: "S"}
	if !wantsDelegation(true, e, []*Agent{s}) {
		t.Fatal("hierarchical should delegate when peers exist")
	}
}
