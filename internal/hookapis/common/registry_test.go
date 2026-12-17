package common

import (
	"os"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestRegistry_Installers(t *testing.T) {
	var r Registry
	if got, ok := r.Installers(""); !ok || len(got) != 0 {
		t.Fatalf("empty registry Installers = %v, %t, want no installers and success", got, ok)
	}
	const bPath = "b.json"
	r.Register("b", nil, FlatHookConfig{File: bPath}.HookConfig(), 0, nil)
	r.Register("a", nil, FlatHookConfig{File: "a.json"}.HookConfig(), 0, nil)
	all, ok := r.Installers("")
	if !ok || len(all) != 2 {
		t.Fatalf("lookup found %d installers, ok = %t", len(all), ok)
	}
	var paths []string
	call := InstallCall{
		GetHooks: func(string) []Hook { return nil },
		Stat: func(path string) (os.FileInfo, error) {
			paths = append(paths, path)
			return nil, os.ErrNotExist
		},
	}
	for _, install := range all {
		if err := install(call); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(paths, []string{bPath, "a.json"}) {
		t.Fatalf("checked %v, want b.json then a.json", paths)
	}
	selected, ok := r.Installers("B")
	if !ok || len(selected) != 1 {
		t.Fatalf("lookup B found %d installers, ok = %t", len(selected), ok)
	}
	paths = nil
	if err := selected[0](call); err != nil || !slices.Equal(paths, []string{bPath}) {
		t.Fatalf("installer B checked %v, err = %v", paths, err)
	}
	if got, ok := r.Installers("c"); ok || len(got) != 0 {
		t.Fatalf("Installers(c) = %v, %t, want no installers and failure", got, ok)
	}
}

func TestRegistry_Adapters(t *testing.T) {
	var r Registry
	r.Register("Alpha", func(h Hook) []Hook { return []Hook{h} }, hooks.HookConfig{}, 0, nil)
	r.Register("Beta", func(Hook) []Hook { return nil }, hooks.HookConfig{}, 0, nil)

	got := r.Adapters()
	if len(got) != 2 || len(got[0](Hook{})) != 1 || len(got[1](Hook{})) != 0 {
		t.Fatalf("Adapters = %v, want the adapters of alpha and beta in that order", got)
	}
	got[0] = nil
	if r.Adapters()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}

func TestRegistry_Runner_ignoresCase(t *testing.T) {
	var r Registry
	r.Register("Alpha", nil, hooks.HookConfig{}, 0, nil)

	_, known := r.Runner("ALPHA")
	_, unknown := r.Runner("beta")

	if !known || unknown {
		t.Fatalf("Runner found alpha = %t and beta = %t, want only alpha", known, unknown)
	}
}
