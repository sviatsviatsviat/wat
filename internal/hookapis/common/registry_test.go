package common

import "testing"

func TestRegistry_Installers(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "b"}, 0, nil)
	r.Register(Agent{Name: "a"}, 0, nil)
	r.Installers("")[0].agent = "changed"
	if got := r.Installers(""); len(got) != 2 || got[0].agent != "b" || got[1].agent != "a" {
		t.Fatalf("Installers = %v, want b and a in registration order", got)
	}
	if got := r.Installers("A"); len(got) != 1 || got[0].agent != "a" {
		t.Fatalf("Installers(A) = %v, want a", got)
	}
	if got := r.Installers("c"); len(got) != 0 {
		t.Fatalf("Installers(c) = %v, want none", got)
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
