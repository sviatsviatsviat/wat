package hooktest_test

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const moduleNameError = "module name"

func noRun(context.Context, *checksapi.Repo) error { return nil }

func targeting() hooktest.Targeting {
	return hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}
}

// plain returns the Checks of a module whose Plain checks are named names.
func plain(names ...string) func(setting.Source) []checksapi.Check {
	return func(src setting.Source) []checksapi.Check {
		var out []checksapi.Check
		for _, n := range names {
			out = append(out, checksapi.Plain(src, n, "", noRun))
		}
		return out
	}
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
				{Name: "gh", Checks: plain("pr-title", "labels")},
				{Name: "docs", Checks: plain("pr-title")},
			},
		},
		{name: "empty module name", mods: []hooktest.Module{{Name: ""}}, wantErr: moduleNameError},
		{name: "uppercase module name", mods: []hooktest.Module{{Name: "Gh"}}, wantErr: moduleNameError},
		{name: "slash in module name", mods: []hooktest.Module{{Name: "a/b"}}, wantErr: moduleNameError},
		{name: "trailing hyphen", mods: []hooktest.Module{{Name: "gh-"}}, wantErr: moduleNameError},
		{name: "duplicate module", mods: []hooktest.Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{name: "empty check name", mods: []hooktest.Module{{Name: "gh", Checks: plain("")}}, wantErr: "check name"},
		{name: "dot in check name", mods: []hooktest.Module{{Name: "gh", Checks: plain("a.b")}}, wantErr: "check name"},
		{name: "check named enabled", mods: []hooktest.Module{{Name: "gh", Checks: plain("enabled")}}, wantErr: `check name "enabled" is reserved`},
		{name: "check named hooks", mods: []hooktest.Module{{Name: "gh", Checks: plain("hooks")}}, wantErr: `check name "hooks" is reserved`},
		{name: "duplicate check", mods: []hooktest.Module{{Name: "gh", Checks: plain("x", "x")}}, wantErr: `check "x" is defined more than once`},
		{name: "valid hooks", mods: []hooktest.Module{{Name: "gh", Hooks: []common.Hook{targeting(), targeting()}}, {Name: "docs", Hooks: []common.Hook{targeting()}}}},
		{
			name:    "hook without targets",
			mods:    []hooktest.Module{{Name: "gh", Hooks: []common.Hook{targeting(), hooktest.Targeting{}}}},
			wantErr: `hook 2 targets no native event`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hooktest.Validate(hooktest.Build(hooktest.Agents(), tt.mods...))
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
