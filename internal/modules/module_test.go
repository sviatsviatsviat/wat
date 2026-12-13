package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type ghSettings struct {
	settings.Switch
}

func TestRegistryModule_appliesTheMergedSwitchToChecksAndHooks(t *testing.T) {
	for content, want := range map[string]int{`{}`: 1, `{"gh": {"enabled": false}}`: 0} {
		cfg, err := settings.Parse([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		r := NewRegistry(cfg, map[string]common.Adapter{
			"alpha": func(h common.Hook) []common.Hook { return []common.Hook{h} },
			"beta":  func(common.Hook) []common.Hook { return nil },
		})

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(common.Hook{})

		alpha, beta := r.Hooks("Alpha"), r.Hooks("beta")
		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(alpha) != want || len(beta) != 0 {
			t.Errorf("%s: settings = %+v, checks = %+v, hooks = %v and %v, want %d of each for alpha", content, *s, r.Checks(), alpha, beta, want)
		}
	}
}
