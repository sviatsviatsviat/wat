package dispatch

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// modeSettings are the hook settings of a module in the tests.
type modeSettings struct{ Mode string }

func (s *modeSettings) Bind(b *setting.Binder) { b.String("mode", &s.Mode, "", "") }

func TestRun_hooksGetTheEnvOfTheirModule(t *testing.T) {
	failing := checksapi.Check{Name: "broken", Run: func(context.Context, *checksapi.Repo) error { return errors.New("no access") }}
	finding := checksapi.Check{Name: "style", Run: func(_ context.Context, r *checksapi.Repo) error {
		r.Fail("a.md:1", badName)
		return nil
	}}
	other := checksapi.Check{Name: otherName, Run: func(_ context.Context, r *checksapi.Repo) error {
		r.Fail("", "from the other module")
		return nil
	}}

	var gotRoot string
	var gotSettings any
	var gotFindings []checksapi.Finding
	var gotErr error
	probe := hook("probe", func(ctx context.Context, env common.Env, _ common.Event) (common.Output, error) {
		gotRoot = env.Root()
		gotSettings = env.Settings()
		gotFindings, gotErr = env.Checks(ctx)
		return nil, nil
	})
	settings := &modeSettings{Mode: "strict"}
	c := &config.Config{Modules: []config.Enabled{
		{Module: modules.Module{Name: otherName}, Checks: []config.EnabledCheck{{Check: other, Run: other.Run}}, Settings: &modeSettings{Mode: "other"}},
		{Module: modules.Module{Name: "docs", Hooks: []common.Hook{probe}}, Checks: []config.EnabledCheck{{Check: finding, Run: finding.Run}, {Check: failing, Run: failing.Run}}, Settings: settings},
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
	want := []checksapi.Finding{{Module: "docs", Check: "style", Where: "a.md:1", Message: badName}}
	if !reflect.DeepEqual(gotFindings, want) {
		t.Fatalf("Checks findings = %v, want %v (only the module's own checks)", gotFindings, want)
	}
	if gotErr == nil || !strings.Contains(gotErr.Error(), "docs/broken: could not check: no access") {
		t.Fatalf("Checks error = %v, want the failed check named", gotErr)
	}
}

func TestModuleEnv_Checks(t *testing.T) {
	ran := 0
	ok := checksapi.Check{Name: "ok", Run: func(context.Context, *checksapi.Repo) error { ran++; return nil }}
	bad := checksapi.Check{Name: badName, Run: func(_ context.Context, r *checksapi.Repo) error {
		ran++
		r.Fail("", "partial finding")
		return errors.New("boom")
	}}
	env := moduleEnv{root: "/r", module: "m", checks: []config.EnabledCheck{{Check: bad, Run: bad.Run}, {Check: ok, Run: ok.Run}}}
	findings, err := env.Checks(context.Background())
	if ran != 2 {
		t.Fatalf("checks run = %d, want both despite the failure", ran)
	}
	if len(findings) != 1 || findings[0].Message != "partial finding" {
		t.Fatalf("findings = %v, want the one reported before the failure", findings)
	}
	if err == nil || !strings.Contains(err.Error(), "m/bad: could not check: boom") {
		t.Fatalf("error = %v", err)
	}

	none, err := moduleEnv{root: "/r", module: "m"}.Checks(context.Background())
	if none != nil || err != nil {
		t.Fatalf("no checks: findings = %v, err = %v, want nil and nil", none, err)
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
