package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

type ghSettings struct {
	settings.Switch
}

func TestRegistryModule_appliesTheMergedSwitchToChecksAndHooks(t *testing.T) {
	for off, want := range map[bool]int{false: 1, true: 0} {
		r := NewRegistry(stubConfig{off: off})

		s, m := r.Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}})
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(stubHook{})

		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(r.Hooks()) != want {
			t.Errorf("off %t: settings = %+v, checks = %+v, hooks = %d, want %d of each", off, *s, r.Checks(), len(r.Hooks()), want)
		}
	}
}
