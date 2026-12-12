package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/settings"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

type ghSettings struct {
	settings.Switch
}

func TestRegistrarModule_appliesTheMergedSwitchToChecksAndHooks(t *testing.T) {
	for table, want := range map[string]int{`{}`: 1, `{"enabled": false}`: 0} {
		cfg := &settingstest.Config{Modules: map[string]string{"gh": table}}
		r := NewRegistry(&common.Registry{})

		s, m := NewRegistrar(cfg, r).Module("gh", ghSettings{Switch: settings.Switch{Enabled: true}})
		m.AddCheck(true, "size", "", nil)
		m.AddCheck(false, "off", "", nil)
		m.AddHook(stubHook{})

		if s.Enabled != (want == 1) || len(r.Checks()) != want || len(r.Hooks()) != want {
			t.Errorf("table %s: settings = %+v, checks = %+v, hooks = %d, want %d of each", table, *s, r.Checks(), len(r.Hooks()), want)
		}
	}
}
