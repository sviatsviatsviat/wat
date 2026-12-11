package modules

import (
	"context"
	"fmt"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	claudeAgent = "claude"
	stopEvent   = "Stop"
)

// module returns the Source of module gh in the config of r, as r.Module hands
// it over, with gh enabled by default.
func module(t *testing.T, r *Registry) setting.Source {
	t.Helper()
	var got setting.Source
	r.Module("gh", true, func(src setting.Source) { got = src })
	if got == nil || got.Name() != "gh" {
		t.Fatalf("Module gave %v, want the module gh", got)
	}
	return got
}

func TestRegistry_Module_alwaysCallsAdd(t *testing.T) {
	tests := []struct {
		name    string
		cfg     settingtest.Config
		on      bool
		enabled bool
	}{
		{name: "an enabled module", cfg: settingtest.Config{}, on: true, enabled: true},
		{name: "a module that is on by default", cfg: settingtest.Config{"gh": {}}, on: true, enabled: true},
		{name: "a module that is off by default", cfg: settingtest.Config{}, on: false, enabled: false},
		{name: "a module the file disables", cfg: settingtest.Config{"gh": {Disabled: true}}, on: true, enabled: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRegistry(&common.Registry{}, tt.cfg)
			calls := 0
			r.Module("gh", tt.on, func(src setting.Source) {
				calls++
				if src.Enabled() != tt.enabled {
					t.Errorf("Enabled() = %t, want %t", src.Enabled(), tt.enabled)
				}
			})
			if calls != 1 {
				t.Fatalf("add called %d times, want once whether the module is enabled or not", calls)
			}
		})
	}
}

func TestRegistry_AddHook_dropsTheHooksOfADisabledModule(t *testing.T) {
	r := NewRegistry(&common.Registry{}, settingtest.Config{"off": {Disabled: true}})
	on, off := r.cfg.Module("on", true), r.cfg.Module("off", true)
	r.AddHook(off, stubHook{})
	r.AddHook(on, stubHook{})
	r.AddHook(off, portableStub{stopEvent})

	hooks := r.Hooks()
	if len(hooks) != 1 || hooks[0].(Hook).Module != "on" {
		t.Fatalf("hooks = %#v, want only the hook of the enabled module", hooks)
	}
}

func TestRegistry_AddHook(t *testing.T) {
	var agents common.Registry
	agents.Add(stubManifest{claudeAgent, []string{stopEvent}})
	agents.Add(stubManifest{"cursor", []string{stopEvent, "Other"}})
	native := stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "Native"}}}
	r := NewRegistry(&agents, settingtest.Config{})
	gh := module(t, r)
	for _, h := range []common.Hook{native, portableStub{stopEvent}, portableStub{"Nobody"}} {
		r.AddHook(gh, h)
	}
	hooks := r.Hooks()

	if len(hooks) != 3 || hooks[0].Targets()[0].Event != "Native" {
		t.Fatalf("hooks = %#v, want the native hook kept first", hooks)
	}
	var stop []string
	for _, target := range hooks[1].Targets() {
		stop = append(stop, fmt.Sprintf("%s/%s", target.Agent, target.Event))
	}
	if len(stop) != 2 || stop[0] != "claude/Stop" || stop[1] != "cursor/Stop" {
		t.Fatalf("resolved Stop targets = %v, want claude then cursor", stop)
	}
	if len(hooks[2].Targets()) != 0 {
		t.Fatal("a portable hook no agent adopts must target nothing")
	}
}

func TestRegistry_AddHook_namesTheModuleInAnError(t *testing.T) {
	r := NewRegistry(&common.Registry{}, settingtest.Config{})
	gh := module(t, r)
	r.AddHook(gh, portableStub{stopEvent})
	r.AddHook(gh, stubHook{})
	target := common.Target{Agent: claudeAgent, Event: stopEvent}

	_, err := r.Hooks()[0].Invoke(context.Background(), nil, target, nil)
	if err == nil || err.Error() != "module gh: Stop: unresolved" {
		t.Fatalf("error = %v, want the module and event before the hook's error", err)
	}
	if out, err := r.Hooks()[1].Invoke(context.Background(), nil, target, nil); out != nil || err != nil {
		t.Fatalf("Invoke = (%v, %v), want the hook's own result", out, err)
	}
}

func TestRegistry_AddCheck_keepsTheChecksThatAreNotEnabled(t *testing.T) {
	run := func(context.Context, *checksapi.Repo) error { return nil }
	r := NewRegistry(&common.Registry{}, settingtest.Config{"gh": {Off: []string{"off"}}})
	src := module(t, r)
	r.AddCheck(checksapi.Plain(src, "on", "", run))
	r.AddCheck(checksapi.Plain(src, "off", "", run))

	got := r.Checks()
	if len(got) != 2 || got[0].Name != "gh/on" || !got[0].Enabled() || got[1].Name != "gh/off" || got[1].Enabled() {
		t.Fatalf("checks = %+v, want gh/on enabled then gh/off disabled", got)
	}
}

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(&common.Registry{}, settingtest.Config{})
	src := module(t, r)
	r.AddCheck(checksapi.Plain(src, "x", "", nil))
	r.AddHook(src, stubHook{})
	r.Checks()[0].Name = "changed"
	r.Hooks()[0] = nil
	if r.Checks()[0].Name != "gh/x" || r.Hooks()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}

// hookSettings are the hook settings of the tests of WithHookSettings.
type hookSettings struct {
	Base string `json:"base"`
}

func TestWithHookSettings_bindsTheTableWhetherOrNotTheModuleIsEnabled(t *testing.T) {
	for _, off := range []bool{false, true} {
		src := &settingtest.Source{Module: "gh", Disabled: off, Tables: map[string]string{"hooks": `{"base": "dev"}`}}
		r := NewRegistry(&common.Registry{}, settingtest.Config{"gh": src})
		def := hookSettings{Base: "main"}
		var got *hookSettings
		WithHookSettings(r, "gh", true, def, func(s setting.Source, hs *hookSettings) {
			got = hs
			r.AddHook(s, stubHook{})
		})
		if got == nil || got.Base != "dev" || def.Base != "main" {
			t.Fatalf("disabled = %t: settings = %+v, defaults = %+v, want the table merged into a copy", off, got, def)
		}
		if hooks := r.Hooks(); len(hooks) != map[bool]int{false: 1, true: 0}[off] {
			t.Fatalf("disabled = %t: %d hooks", off, len(hooks))
		}
	}
}

func TestRegistry_PlainCheck(t *testing.T) {
	r := NewRegistry(&common.Registry{}, settingtest.Config{"docs": {Off: []string{"links"}}})
	r.PlainCheck("docs", true, "links", "Links.", func(context.Context, *checksapi.Repo) error { return nil })
	r.PlainCheck("ci", true, "pins", "Pins.", func(context.Context, *checksapi.Repo) error { return nil })

	got := r.Checks()
	if len(got) != 2 || got[0].Name != "docs/links" || got[0].Enabled() || got[1].Name != "ci/pins" || !got[1].Enabled() {
		t.Fatalf("checks = %+v, want docs/links disabled and ci/pins enabled", got)
	}
}
