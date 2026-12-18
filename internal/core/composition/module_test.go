package composition

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type ghSettings struct {
	settings.Switch
}

func hookOf(agent, event string) hooks.Hook {
	return hooks.Hook{Target: hooks.Target{Agent: agent, Event: event}}
}

func registryWith(cfg *settings.Config, adapters ...adapters.Adapter) *Registry {
	r := NewRegistry(cfg)
	for _, a := range adapters {
		r.RegisterAdapter(a)
	}
	return r
}

func adaptTo(from, agent string) adapters.Adapter {
	return adapters.Adapter{From: from, To: agent, Adapt: func(h hooks.Hook) []hooks.Hook {
		return []hooks.Hook{hookOf(agent, "Native"+h.Target.Event)}
	}}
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
		r := registryWith(cfg, adaptTo("portable", "alpha"))

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(hookOf("portable", "Stop"))

		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(r.Hooks("portable")) != want || len(r.Hooks("alpha")) != want {
			t.Errorf("%s: settings = %+v, checks = %+v, hooks = %v and %v, want %d of each", content, *s, r.Checks(), r.Hooks("portable"), r.Hooks("alpha"), want)
		}
	}
}

func TestModuleAddCommitMessageCheck_marksTheCheckOnlyWhenOn(t *testing.T) {
	r := NewRegistry(nil)

	Module{registry: r, name: "gh", on: true}.AddCommitMessageCheck(true, "message", "", nil)
	Module{registry: r, name: "gh", on: true}.AddCommitMessageCheck(false, "disabled", "", nil)
	Module{registry: r, name: "off"}.AddCommitMessageCheck(true, "message", "", nil)

	if got := r.Checks(); len(got) != 1 || got[0].Name != "gh.message" || !got[0].NeedsCommitMessage {
		t.Fatalf("checks = %+v, want only gh.message, which needs a commit message", got)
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
