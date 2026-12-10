package modules

import (
	"context"
	"fmt"
	"reflect"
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

func stub() stubHook {
	return stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "PreToolUse"}}}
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

func TestRegistry_Add_guardsTheChecksTheSourceDoesNotEnable(t *testing.T) {
	tests := []struct {
		name       string
		src        *settingtest.Source
		wantModule bool
		wantRan    []string
	}{
		{name: "enabled module", src: &settingtest.Source{Off: []string{"off"}}, wantModule: true, wantRan: []string{"on"}},
		{name: "disabled module", src: &settingtest.Source{Disabled: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran []string
			check := func(name string) checksapi.Check {
				return checksapi.Plain(name, "", func(context.Context, *checksapi.Repo) error {
					ran = append(ran, name)
					return nil
				})
			}
			r := NewRegistry(&common.Registry{})
			r.Add(settingtest.Store{"gh": tt.src}, "gh", "", func(setting.Source) []checksapi.Check {
				return []checksapi.Check{check("on"), check("off")}
			}, nil)
			m := r.Modules()[0]

			for _, c := range m.Checks {
				if err := c.Run(context.Background(), checksapi.NewRepo(t.TempDir(), "gh", c.Name)); err != nil {
					t.Fatal(err)
				}
			}
			if m.Enabled() != tt.wantModule || !reflect.DeepEqual(ran, tt.wantRan) {
				t.Fatalf("Enabled = %t, checks run = %q; want %t and %q", m.Enabled(), ran, tt.wantModule, tt.wantRan)
			}
			if got := m.Checks[0].Enabled(); got != tt.wantModule {
				t.Fatalf("check on Enabled = %t, want %t", got, tt.wantModule)
			}
			if m.Checks[1].Enabled() {
				t.Fatal("check off is enabled, want the check the Source switched off disabled")
			}
		})
	}
}

func TestRegistry_Add_givesADisabledModuleNoHooks(t *testing.T) {
	var agents common.Registry
	agents.Add(stubManifest{claudeAgent, []string{stopEvent}})
	hooks := hooksOf(portableStub{stopEvent}, stub())
	tests := []struct {
		name      string
		src       *settingtest.Source
		wantHooks int
	}{
		{name: "enabled module", src: &settingtest.Source{}, wantHooks: 2},
		{name: "disabled module", src: &settingtest.Source{Disabled: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRegistry(&agents)
			r.Add(settingtest.Store{"gh": tt.src}, "gh", "", nil, hooks)
			if got := len(r.Modules()[0].Hooks); got != tt.wantHooks {
				t.Fatalf("module has %d hooks, want %d", got, tt.wantHooks)
			}
		})
	}
}
