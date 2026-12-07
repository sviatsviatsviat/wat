package dispatch

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestRun_hooksGetTheEnvOfTheirModule(t *testing.T) {
	var gotRoot string
	var gotSettings any
	probe := hook("probe", func(_ context.Context, env common.Env, _ common.Event) (common.Output, error) {
		gotRoot = env.Root()
		gotSettings = env.Settings()
		return nil, nil
	})
	settings := &modeSettings{Mode: "strict"}
	c := &config.Config{Modules: []config.Enabled{
		{Module: modules.Module{Name: otherName}, Settings: &modeSettings{Mode: "other"}},
		{Module: modules.Module{Name: "docs", Hooks: []common.Hook{probe}}, Settings: settings},
	}}

	if got := run(t, c, `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
	if gotRoot != "/repo" {
		t.Fatalf("Root = %q, want /repo", gotRoot)
	}
	if gotSettings != any(settings) {
		t.Fatalf("Settings = %v, want the settings of the hook's own module", gotSettings)
	}
}

func TestModuleEnv_Settings(t *testing.T) {
	if got := (moduleEnv{}).Settings(); got != nil {
		t.Fatalf("Settings of a module without settings = %v, want nil", got)
	}
	s := &modeSettings{Mode: "m"}
	got, err := common.SettingsOf[modeSettings](moduleEnv{settings: s})
	if err != nil || got != s {
		t.Fatalf("SettingsOf = %v, %v, want the module's settings", got, err)
	}
	if _, err := common.SettingsOf[modeSettings](moduleEnv{}); err == nil {
		t.Fatal("SettingsOf without settings = nil error, want one")
	}
}
