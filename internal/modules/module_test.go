package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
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
		r := NewRegistry(cfg)

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}}, nil)
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(stubHook{})

		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(r.Hooks()) != want {
			t.Errorf("%s: settings = %+v, checks = %+v, hooks = %d, want %d of each", content, *s, r.Checks(), len(r.Hooks()), want)
		}
	}
}
