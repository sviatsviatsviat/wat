package common

import "testing"

func TestRegistry_Agents(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "a"}, 0, nil)
	r.Register(Agent{Name: "b"}, 0, nil)
	r.Agents()[0].Name = "changed"
	if got := r.Agents(); len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("Agents = %v", got)
	}
}

func TestRegistry_Runner_ignoresCase(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "Alpha"}, 0, nil)

	_, known := r.Runner("ALPHA")
	_, unknown := r.Runner("beta")

	if !known || unknown {
		t.Fatalf("Runner found alpha = %t and beta = %t, want only alpha", known, unknown)
	}
}
