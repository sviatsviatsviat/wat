package modules

import (
	"context"
	"fmt"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	claudeAgent = "claude"
	stopEvent   = "Stop"
)

func TestRegistry_AddHook(t *testing.T) {
	var agents common.Registry
	agents.Add(stubManifest{claudeAgent, []string{stopEvent}})
	agents.Add(stubManifest{"cursor", []string{stopEvent, "Other"}})
	native := stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "Native"}}}
	r := NewRegistry(&agents)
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
	r := NewRegistry(&common.Registry{})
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
	r := NewRegistry(&common.Registry{})
	r.AddCheck(checksapi.New("gh", "on", "", true, run))
	r.AddCheck(checksapi.New("gh", "off", "", false, run))

	got := r.Checks()
	if len(got) != 2 || got[0].Name != "gh/on" || !got[0].Enabled() || got[1].Name != "gh/off" || got[1].Enabled() {
		t.Fatalf("checks = %+v, want gh/on enabled then gh/off disabled", got)
	}
}

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(&common.Registry{})
	r.AddCheck(checksapi.New("gh", "x", "", true, nil))
	r.AddHook("gh", stubHook{})
	r.Checks()[0].Name = "changed"
	r.Hooks()[0] = nil
	if r.Checks()[0].Name != "gh/x" || r.Hooks()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
