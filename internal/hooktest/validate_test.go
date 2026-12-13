package hooktest_test

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

const (
	moduleNameError = "module name"
	checkNameError  = "check name"
)

func noRun(context.Context, *checksapi.Repo) error { return nil }

func unadapted() hooktest.Targeting {
	return hooktest.Targeting{{Agent: "delta", Event: "PreToolUse"}}
}

func portable() common.Hook { return hooktest.StopModule().Hooks[0] }

func plain(names ...string) []hooktest.Check {
	var out []hooktest.Check
	for _, n := range names {
		out = append(out, hooktest.Check{Name: n, Run: noRun})
	}
	return out
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mods    []hooktest.Module
		wantErr string
	}{
		{name: "empty list", mods: nil},
		{name: "module without checks", mods: []hooktest.Module{{Name: "gh"}}},
		{
			name: "valid",
			mods: []hooktest.Module{
				{Name: "gh", Checks: plain("prTitle", "labels")},
				{Name: "docs", Checks: plain("prTitle")},
			},
		},
		{name: "empty module name", mods: []hooktest.Module{{Name: ""}}, wantErr: moduleNameError},
		{name: "uppercase module name", mods: []hooktest.Module{{Name: "Gh"}}, wantErr: moduleNameError},
		{name: "slash in module name", mods: []hooktest.Module{{Name: "a/b"}}, wantErr: moduleNameError},
		{name: "hyphen in module name", mods: []hooktest.Module{{Name: "gh-x"}}, wantErr: moduleNameError},
		{name: "hyphen in check name", mods: []hooktest.Module{{Name: "gh", Checks: plain("pr-title")}}, wantErr: checkNameError},
		{name: "duplicate module", mods: []hooktest.Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{name: "empty check name", mods: []hooktest.Module{{Name: "gh", Checks: plain("")}}, wantErr: checkNameError},
		{name: "dot in check name", mods: []hooktest.Module{{Name: "gh", Checks: plain("a.b")}}, wantErr: checkNameError},
		{name: "bad name of a check that is off", mods: []hooktest.Module{{Name: "gh", Off: true, Checks: plain("pr-title")}}, wantErr: checkNameError},
		{name: "check named enabled", mods: []hooktest.Module{{Name: "gh", Checks: plain("enabled")}}, wantErr: `check name "enabled" is reserved`},
		{name: "check named hooks", mods: []hooktest.Module{{Name: "gh", Checks: plain("hooks")}}, wantErr: `check name "hooks" is reserved`},
		{name: "duplicate check", mods: []hooktest.Module{{Name: "gh", Checks: plain("x", "x")}}, wantErr: `check "x" is defined more than once`},
		{name: "valid hooks", mods: []hooktest.Module{{Name: "gh", Hooks: []common.Hook{portable(), portable()}}, {Name: "docs", Hooks: []common.Hook{portable()}}}},
		{
			name:    "hook no agent adapts",
			mods:    []hooktest.Module{{Name: "gh", Hooks: []common.Hook{portable(), unadapted()}}},
			wantErr: `no agent adapts hook 2`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hooktest.Validate(hooktest.FakeAgents(), hooktest.Build(tt.mods...))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_aCheckThatIsOffByDefault(t *testing.T) {
	type moduleSettings struct {
		settings.Switch
		Check settings.Switch
	}
	build := func(cfg settings.Config) *modules.Registry {
		r := modules.NewRegistry(cfg)
		s, m := r.Module("gh", moduleSettings{})
		m.AddCheck(s.Check.Enabled, "pr-title", "", nil)
		return r
	}

	if err := hooktest.Validate(hooktest.FakeAgents(), build); err == nil || !strings.Contains(err.Error(), checkNameError) {
		t.Fatalf("Validate = %v, want error containing %q", err, checkNameError)
	}
}
