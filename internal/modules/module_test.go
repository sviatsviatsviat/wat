package modules

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type ghSettings struct {
	settings.Switch
}

func hookOf(agent, event string) common.Hook {
	return common.Hook{Target: common.Target{Agent: agent, Event: event}}
}

func adaptTo(from, agent string) common.Adapter {
	return func(h common.Hook) []common.Hook {
		if h.Target.Agent != from {
			return nil
		}
		return []common.Hook{hookOf(agent, "Native"+h.Target.Event)}
	}
}

func targets(hooks []common.Hook) []string {
	var got []string
	for _, h := range hooks {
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
		r := NewRegistry(cfg, []common.Adapter{adaptTo("portable", "alpha")})

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(hookOf("portable", "Stop"))

		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(r.Hooks("portable")) != want || len(r.Hooks("alpha")) != want {
			t.Errorf("%s: settings = %+v, checks = %+v, hooks = %v and %v, want %d of each", content, *s, r.Checks(), r.Hooks("portable"), r.Hooks("alpha"), want)
		}
	}
}

func TestModuleAddHook_addsAHookForItsTargetAndForWhatAdaptersMakeOfIt(t *testing.T) {
	cfg, err := settings.Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	r := NewRegistry(cfg, []common.Adapter{adaptTo("portable", "alpha"), adaptTo("portable", "beta"), adaptTo("other", "beta")})
	_, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)

	m.AddHook(hookOf("portable", "Stop"), hookOf("gamma", "Stop"), hookOf("portable", "PreTool"))

	for agent, want := range map[string][]string{
		"portable": {"portable Stop", "portable PreTool"},
		"Alpha":    {"alpha NativeStop", "alpha NativePreTool"},
		"beta":     {"beta NativeStop", "beta NativePreTool"},
		"gamma":    {"gamma Stop"},
		"delta":    nil,
	} {
		if got := targets(r.Hooks(agent)); !slices.Equal(got, want) {
			t.Errorf("Hooks(%q) = %v, want %v", agent, got, want)
		}
	}
}
