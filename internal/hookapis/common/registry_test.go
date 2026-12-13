package common

import "testing"

func TestRegistry_Installers(t *testing.T) {
	var r Registry
	if got, ok := r.Installers(""); !ok || len(got) != 0 {
		t.Fatalf("empty registry Installers = %v, %t, want no installers and success", got, ok)
	}
	r.Register(Agent{Name: "b"}, 0, nil)
	r.Register(Agent{Name: "a"}, 0, nil)
	all, ok := r.Installers("")
	if !ok || len(all) != 2 || all[0].agent != "b" || all[1].agent != "a" {
		t.Fatalf("Installers = %v, %t, want b and a in registration order", all, ok)
	}
	all[0].agent = "changed"
	if got, ok := r.Installers("B"); !ok || len(got) != 1 || got[0].agent != "b" {
		t.Fatalf("Installers(B) = %v, %t, want b", got, ok)
	}
	if got, ok := r.Installers("c"); ok || len(got) != 0 {
		t.Fatalf("Installers(c) = %v, %t, want no installers and failure", got, ok)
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
