package modules

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	claudeAgent     = "claude"
	moduleNameError = "module name"
	stopEvent       = "Stop"
)

func noop(context.Context, *checksapi.Repo) error { return nil }

func stub() stubHook {
	return stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "PreToolUse"}}}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mods    []Module
		wantErr string
	}{
		{name: "empty list", mods: nil},
		{name: "module without checks", mods: []Module{{Name: "gh"}}},
		{
			name: "valid",
			mods: []Module{
				{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("pr-title", "", noop), checksapi.Plain("labels", "", noop)}},
				{Name: "docs", Checks: []checksapi.Check{checksapi.Plain("pr-title", "", noop)}},
			},
		},
		{name: "empty module name", mods: []Module{{Name: ""}}, wantErr: moduleNameError},
		{name: "uppercase module name", mods: []Module{{Name: "Gh"}}, wantErr: moduleNameError},
		{name: "slash in module name", mods: []Module{{Name: "a/b"}}, wantErr: moduleNameError},
		{name: "trailing hyphen", mods: []Module{{Name: "gh-"}}, wantErr: moduleNameError},
		{name: "duplicate module", mods: []Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{
			name:    "empty check name",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("", "", noop)}}},
			wantErr: "check name",
		},
		{
			name:    "dot in check name",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("a.b", "", noop)}}},
			wantErr: "check name",
		},
		{
			name:    "duplicate check",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("x", "", noop), checksapi.Plain("x", "", noop)}}},
			wantErr: `check "x" is defined more than once`,
		},
		{name: "zero check", mods: []Module{{Name: "gh", Checks: []checksapi.Check{{Name: "x"}}}}, wantErr: `check "x" has no run function`},
		{name: "Plain without run", mods: []Module{{Name: "gh", Checks: []checksapi.Check{checksapi.Plain("x", "", nil)}}}, wantErr: `check "x" has no run function`},
		{name: "valid hooks", mods: []Module{{Name: "gh", Hooks: []common.Hook{stub(), stub()}}, {Name: "docs", Hooks: []common.Hook{stub()}}}},
		{
			name:    "hook without targets",
			mods:    []Module{{Name: "gh", Hooks: []common.Hook{stub(), stubHook{}}}},
			wantErr: `hook 2 targets no native event`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.mods)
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

func TestValidate_checkWithSettings(t *testing.T) {
	c := checksapi.New(&settingtest.Source{}, "x", "", func(context.Context, *checksapi.Repo, *noKeys) error { return nil })
	if err := Validate([]Module{{Name: "gh", Checks: []checksapi.Check{c}}}); err != nil {
		t.Fatalf("Validate = %v, want a check made by New to be valid", err)
	}
}

// hooksOf returns a hooks builder that ignores its Source and returns hooks.
func hooksOf(hooks ...common.Hook) func(setting.Source) []common.Hook {
	return func(setting.Source) []common.Hook { return hooks }
}

func TestRegistry_Add(t *testing.T) {
	var agents common.Registry
	agents.Add(stubManifest{claudeAgent, []string{stopEvent}})
	agents.Add(stubManifest{"cursor", []string{stopEvent, "Other"}})
	native := stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "Native"}}}
	hooks := []common.Hook{native, portableStub{stopEvent}, portableStub{"Nobody"}}
	r := NewRegistry(&agents)
	r.Add(settingtest.Store{}, "gh", "GitHub", nil, hooksOf(hooks...))
	r.Add(settingtest.Store{}, "bare", "", nil, nil)
	got := r.Modules()

	if len(got) != 2 || got[0].Name != "gh" || got[0].Summary != "GitHub" || got[1].Name != "bare" {
		t.Fatalf("modules = %+v, want gh then bare", got)
	}
	resolved := got[0].Hooks
	if len(resolved) != 3 || resolved[0].Targets()[0].Event != "Native" {
		t.Fatalf("hooks = %#v, want the native hook kept first", resolved)
	}
	var stop []string
	for _, target := range resolved[1].Targets() {
		stop = append(stop, fmt.Sprintf("%s/%s", target.Agent, target.Event))
	}
	if len(stop) != 2 || stop[0] != "claude/Stop" || stop[1] != "cursor/Stop" {
		t.Fatalf("resolved Stop targets = %v, want claude then cursor", stop)
	}
	if len(resolved[2].Targets()) != 0 {
		t.Fatal("a portable hook no agent adopts must target nothing")
	}
	if err := Validate(got); err == nil {
		t.Fatal("Validate accepted a portable hook that no agent adopts")
	}
	if got[1].Checks != nil || got[1].Hooks != nil {
		t.Fatalf("module without builders = %+v", got[1])
	}
	if _, ok := hooks[1].(portableStub); !ok {
		t.Fatal("Add modified the caller's hooks")
	}
}

func TestRegistry_Add_buildsWithTheSourceOfTheModule(t *testing.T) {
	gh := &settingtest.Source{Tables: map[string]setting.Table{"checks.x": {"kib": int64(9)}, "hooks": {"kib": int64(7)}}}
	var checkKiB, hookKiB int64
	checks := func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.New(src, "x", "", func(_ context.Context, _ *checksapi.Repo, l *kibLimit) error {
			checkKiB = l.KiB
			return nil
		})}
	}
	hooks := BindHooks(func(l *kibLimit) []common.Hook {
		hookKiB = l.KiB
		return nil
	})
	r := NewRegistry(&common.Registry{})
	r.Add(settingtest.Store{"gh": gh}, "gh", "", checks, hooks)
	m := r.Modules()[0]
	if err := m.Checks[0].Run(context.Background(), checksapi.NewRepo(t.TempDir(), "gh", "x")); err != nil {
		t.Fatal(err)
	}
	if checkKiB != 9 || hookKiB != 7 || len(gh.Errs) != 0 {
		t.Fatalf("check saw %d, hooks saw %d, errors %v; want 9 and 7 from the module's file", checkKiB, hookKiB, gh.Errs)
	}
}

func TestRegistry_Modules_returnsACopy(t *testing.T) {
	r := NewRegistry(&common.Registry{})
	r.Add(settingtest.Store{}, "gh", "", nil, nil)
	r.Modules()[0].Name = "changed"
	if got := r.Modules()[0].Name; got != "gh" {
		t.Fatalf("module name = %q after a caller changed its copy, want gh", got)
	}
}
