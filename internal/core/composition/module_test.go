package composition

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type ghSettings struct {
	settings.Switch
}

func hookOf(agent, event string) hooks.Hook {
	return hooks.Hook{Target: hooks.Target{Agent: agent, Event: event}}
}

func targets(hs []hooks.Hook) []string {
	var got []string
	for _, h := range hs {
		got = append(got, fmt.Sprintf("%s %s", h.Target.Agent, h.Target.Event))
	}
	return got
}

func TestRegistryModule_appliesTheMergedSwitchToChecksAndHooks(t *testing.T) {
	for content, want := range map[string]int{`{}`: 1, `{"gh": {"enabled": false}}`: 0} {
		cfg, err := settings.Parse([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		r := NewRegistry(cfg)

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddBranchCheck(true, "added", "", nil)
		m.AddBranchCheck(false, "off", "", nil)
		m.AddHook(hookOf("alpha", "Stop"))

		if s.Enabled != (want == 1) || len(r.Checks()) != 2*want || len(r.Hooks("alpha")) != want {
			t.Errorf("%s: settings = %+v, checks = %+v, hooks = %v, want %d of each kind", content, *s, r.Checks(), r.Hooks("alpha"), want)
		}
	}
}

func TestModuleAddBranchCheck_judgesTheChangesSinceTheBase(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	for _, args := range [][]string{{"init", "--quiet", "-b", "trunk"}, {"commit", "--quiet", "--allow-empty", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "new.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	var got []branch.Change
	r := NewRegistry(nil)
	Module{registry: r, name: "gh", on: true}.AddBranchCheck(true, "added", "", func(_ *checks.Repo, changes []branch.Change) error {
		got = changes
		return boom
	})
	check := r.Checks()[0]
	repo := checks.NewRepo(root)

	repo.Base = "nope"
	if err := check.Run(context.Background(), repo); !errors.Is(err, branch.ErrNoBase) || got != nil {
		t.Fatalf("Run without the base = %v with changes %v, want ErrNoBase and no call", err, got)
	}
	repo.Base = "trunk"
	err := check.Run(context.Background(), repo)

	want := []branch.Change{{Path: "new.txt", New: "x", NewExists: true}}
	if !check.Branch || check.Name != "gh.added" || !errors.Is(err, boom) || !slices.Equal(got, want) {
		t.Fatalf("check = %+v, Run = %v, changes = %+v, want the branch check gh.added to judge %+v", check, err, got, want)
	}
}

func TestModuleAddHook_addsHooksInOrderOnlyWhenOn(t *testing.T) {
	r := NewRegistry(nil)

	Module{registry: r, on: true}.AddHook(hookOf("alpha", "Stop"), hookOf("beta", "PreTool"))
	Module{registry: r}.AddHook(hookOf("gamma", "Stop"))

	if got := targets(r.hooks); !slices.Equal(got, []string{"alpha Stop", "beta PreTool"}) {
		t.Fatalf("hooks = %v, want the two hooks of the module that is on, in order", got)
	}
}
