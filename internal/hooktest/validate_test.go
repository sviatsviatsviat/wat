package hooktest_test

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

const moduleNameError = "module name"

func noRun(context.Context, *checksapi.Repo) error { return nil }

func targeting() hooktest.Targeting {
	return hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mods    []modules.Module
		wantErr string
	}{
		{name: "empty list", mods: nil},
		{name: "module without checks", mods: []modules.Module{{Name: "gh"}}},
		{
			name: "valid",
			mods: []modules.Module{
				{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("pr-title", "", noRun), checksapi.Plain("labels", "", noRun)}},
				{Name: "docs", Checks: []checksapi.Check{checksapi.Plain("pr-title", "", noRun)}},
			},
		},
		{name: "empty module name", mods: []modules.Module{{Name: ""}}, wantErr: moduleNameError},
		{name: "uppercase module name", mods: []modules.Module{{Name: "Gh"}}, wantErr: moduleNameError},
		{name: "slash in module name", mods: []modules.Module{{Name: "a/b"}}, wantErr: moduleNameError},
		{name: "trailing hyphen", mods: []modules.Module{{Name: "gh-"}}, wantErr: moduleNameError},
		{name: "duplicate module", mods: []modules.Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{
			name:    "empty check name",
			mods:    []modules.Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("", "", noRun)}}},
			wantErr: "check name",
		},
		{
			name:    "dot in check name",
			mods:    []modules.Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("a.b", "", noRun)}}},
			wantErr: "check name",
		},
		{
			name:    "duplicate check",
			mods:    []modules.Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("x", "", noRun), checksapi.Plain("x", "", noRun)}}},
			wantErr: `check "x" is defined more than once`,
		},
		{name: "valid hooks", mods: []modules.Module{{Name: "gh", Hooks: []common.Hook{targeting(), targeting()}}, {Name: "docs", Hooks: []common.Hook{targeting()}}}},
		{
			name:    "hook without targets",
			mods:    []modules.Module{{Name: "gh", Hooks: []common.Hook{targeting(), hooktest.Targeting{}}}},
			wantErr: `hook 2 targets no native event`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hooktest.Validate(tt.mods)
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
