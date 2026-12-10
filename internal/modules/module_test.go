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

// module returns the Source of module gh in the store of r, which must enable
// it, as r.Module hands it over.
func module(t *testing.T, r *Registry) setting.Source {
	t.Helper()
	var got setting.Source
	r.Module("gh", "", func(src setting.Source) { got = src })
	if got == nil || got.Name() != "gh" {
		t.Fatalf("Module gave %v, want the enabled module gh", got)
	}
	return got
}

func TestRegistry_Module_recordsTheHeader(t *testing.T) {
	gh := &settingtest.Source{}
	r := NewRegistry(&common.Registry{}, settingtest.Store{"gh": gh})
	r.Module("gh", "GitHub", func(setting.Source) {})
	if gh.Header != "GitHub" {
		t.Fatalf("header = %q, want GitHub", gh.Header)
	}
}

func TestRegistry_Module_ofADisabledModule(t *testing.T) {
	gh := &settingtest.Source{Disabled: true}
	r := NewRegistry(&common.Registry{}, settingtest.Store{"gh": gh})
	r.Module("gh", "GitHub", func(setting.Source) { t.Fatal("add called for a disabled module") })
	if gh.Header != "" {
		t.Fatal("a disabled module recorded a config header")
	}
}

func TestRegistry_AddHook(t *testing.T) {
	var agents common.Registry
	agents.Add(stubManifest{claudeAgent, []string{stopEvent}})
	agents.Add(stubManifest{"cursor", []string{stopEvent, "Other"}})
	native := stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "Native"}}}
	r := NewRegistry(&agents, settingtest.Store{})
	for _, h := range []common.Hook{native, portableStub{stopEvent}, portableStub{"Nobody"}} {
		r.AddHook("gh", h)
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
	r := NewRegistry(&common.Registry{}, settingtest.Store{})
	r.AddHook("gh", portableStub{stopEvent})
	r.AddHook("gh", stubHook{})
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
	r := NewRegistry(&common.Registry{}, settingtest.Store{"gh": {Off: []string{"off"}}})
	src := module(t, r)
	r.AddCheck(checksapi.Plain(src, "on", "", run))
	r.AddCheck(checksapi.Plain(src, "off", "", run))

	got := r.Checks()
	if len(got) != 2 || got[0].Name != "gh/on" || !got[0].Enabled() || got[1].Name != "gh/off" || got[1].Enabled() {
		t.Fatalf("checks = %+v, want gh/on enabled then gh/off disabled", got)
	}
}

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(&common.Registry{}, settingtest.Store{})
	src := module(t, r)
	r.AddCheck(checksapi.Plain(src, "x", "", nil))
	r.AddHook("gh", stubHook{})
	r.Checks()[0].Name = "changed"
	r.Hooks()[0] = nil
	if r.Checks()[0].Name != "gh/x" || r.Hooks()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
