package composition

import (
	"os"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/install"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

func TestRegistry_Installers(t *testing.T) {
	var r Registry
	if got, ok := r.Installers(""); !ok || len(got) != 0 {
		t.Fatalf("empty registry Installers = %v, %t, want no installers and success", got, ok)
	}
	const bPath = "b.json"
	r.Register("b", hooks.HookConfig{Path: bPath}, nil)
	r.Register("a", hooks.HookConfig{Path: "a.json"}, nil)
	all, ok := r.Installers("")
	if !ok || len(all) != 2 {
		t.Fatalf("lookup found %d installers, ok = %t", len(all), ok)
	}
	var paths []string
	call := install.Call{
		GetHooks: func(string) []hooks.Hook { return nil },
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
	if !slices.Equal(paths, []string{"a.json", bPath}) {
		t.Fatalf("checked %v, want a.json then b.json, sorted by agent", paths)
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

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil)
	r.checks = append(r.checks, checks.New("gh", "x", "", nil))
	r.hooks = append(r.hooks, hooks.Hook{Target: hooks.Target{Agent: "alpha", Event: "Stop"}})
	r.Checks()[0].Name = "changed"
	r.Hooks("alpha")[0] = hooks.Hook{}
	if r.Checks()[0].Name != "gh.x" || len(r.Hooks("alpha")) != 1 || r.Hooks("alpha")[0].Target.Event != "Stop" {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}

func TestRegistry_Runner_ignoresCase(t *testing.T) {
	var r Registry
	r.Register("Alpha", hooks.HookConfig{}, nil)

	_, known := r.Runner("ALPHA")
	_, unknown := r.Runner("beta")

	if !known || unknown {
		t.Fatalf("Runner found alpha = %t and beta = %t, want only alpha", known, unknown)
	}
}

func TestRegistry_RegisterRunner_addsNoInstallerOrDoctor(t *testing.T) {
	var r Registry
	r.RegisterRunner("Alpha", nil, nil)

	_, runs := r.Runner("alpha")
	_, installs := r.Installers("alpha")

	if all, _ := r.Installers(""); !runs || installs || len(all) != 0 || len(r.Doctors()) != 0 {
		t.Fatalf("runner = %t, installer = %t, %d installers, %d doctors, want only the runner", runs, installs, len(all), len(r.Doctors()))
	}
}

func TestRegistry_Hooks_returnsTheHooksOfTheAgentInOrder(t *testing.T) {
	r := NewRegistry(nil)
	Module{registry: r, on: true}.AddHook(hookOf("alpha", "Stop"), hookOf("gamma", "Stop"), hookOf("alpha", "PreTool"))

	for agent, want := range map[string][]string{
		"Alpha": {"alpha Stop", "alpha PreTool"},
		"gamma": {"gamma Stop"},
		"delta": nil,
	} {
		if got := targets(r.Hooks(agent)); !slices.Equal(got, want) {
			t.Errorf("Hooks(%q) = %v, want %v", agent, got, want)
		}
	}
}

func TestRegistry_Base(t *testing.T) {
	if got := NewRegistry(nil).Base(); got != "" {
		t.Errorf("Base without a config = %q, want empty", got)
	}
	for _, tt := range []struct{ content, want, wantErr string }{
		{content: `{}`, want: "main"},
		{content: `{"base": "origin/trunk"}`, want: "origin/trunk"},
		{content: `{"base": ""}`, wantErr: "c.json: base: must not be empty"},
	} {
		cfg, err := settings.Parse([]byte(tt.content))
		if err != nil {
			t.Fatal(err)
		}

		got := NewRegistry(cfg).Base()

		var gotErr string
		if err := cfg.Validate("c.json"); err != nil {
			gotErr = err.Error()
		}
		if got != tt.want || gotErr != tt.wantErr {
			t.Errorf("%s: Base = %q, Validate = %q, want %q, %q", tt.content, got, gotErr, tt.want, tt.wantErr)
		}
	}
}
