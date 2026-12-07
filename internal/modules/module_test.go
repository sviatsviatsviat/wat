package modules

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const (
	claudeAgent     = "claude"
	moduleNameError = "module name"
	stopEvent       = "Stop"
)

func noop(context.Context, *checksapi.Repo) error { return nil }

// noKeys are the settings of a check that has no key.
type noKeys struct{}

func (*noKeys) Bind(*setting.Binder) {}

// stubHook is a Hook with a fixed name and targets.
type stubHook struct {
	targets []common.Target
}

func (h stubHook) Targets() []common.Target { return h.targets }
func (stubHook) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, nil
}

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
				{Name: "gh", Checks: []checksapi.Check{{Name: "pr-title", Run: noop}, {Name: "labels", Run: noop}}},
				{Name: "docs", Checks: []checksapi.Check{{Name: "pr-title", Run: noop}}},
			},
		},
		{name: "empty module name", mods: []Module{{Name: ""}}, wantErr: moduleNameError},
		{name: "uppercase module name", mods: []Module{{Name: "Gh"}}, wantErr: moduleNameError},
		{name: "slash in module name", mods: []Module{{Name: "a/b"}}, wantErr: moduleNameError},
		{name: "trailing hyphen", mods: []Module{{Name: "gh-"}}, wantErr: moduleNameError},
		{name: "duplicate module", mods: []Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{
			name:    "empty check name",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{{Run: noop}}}},
			wantErr: "check name",
		},
		{
			name:    "dot in check name",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{{Name: "a.b", Run: noop}}}},
			wantErr: "check name",
		},
		{
			name:    "duplicate check",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{{Name: "x", Run: noop}, {Name: "x", Run: noop}}}},
			wantErr: `check "x" is defined more than once`,
		},
		{
			name:    "nil Run",
			mods:    []Module{{Name: "gh", Checks: []checksapi.Check{{Name: "x"}}}},
			wantErr: "no Run function",
		},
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
	c := checksapi.New("x", "", func(context.Context, *checksapi.Repo, *noKeys) error { return nil })
	if err := Validate([]Module{{Name: "gh", Checks: []checksapi.Check{c}}}); err != nil {
		t.Fatalf("Validate = %v, want a check without Run but with settings to be valid", err)
	}
}

// portableStub has the unresolved behavior of a portable event.
type portableStub struct{ event string }

func (portableStub) Targets() []common.Target { return nil }
func (portableStub) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, errors.New("unresolved")
}

// stubManifest adopts the portableStubs of its events as a hook that targets
// its agent's event of the same name.
type stubManifest struct {
	agent  string
	events []string
}

func (m stubManifest) Adopt(h common.Hook) (common.Hook, bool) {
	stub, ok := h.(portableStub)
	if !ok {
		return nil, false
	}
	for _, e := range m.events {
		if e == stub.event {
			return stubHook{targets: []common.Target{{Agent: m.agent, Event: e}}}, true
		}
	}
	return nil, false
}

func TestResolve(t *testing.T) {
	native := stubHook{targets: []common.Target{{Agent: claudeAgent, Event: "Native"}}}
	mods := []Module{{Name: "gh", Hooks: []common.Hook{native, portableStub{stopEvent}, portableStub{"Nobody"}}}, {Name: "bare"}}
	got := Resolve(mods, stubManifest{claudeAgent, []string{stopEvent}}, stubManifest{"cursor", []string{stopEvent, "Other"}})

	hooks := got[0].Hooks
	if len(hooks) != 3 || hooks[0].Targets()[0].Event != "Native" {
		t.Fatalf("hooks = %#v, want the native hook kept first", hooks)
	}
	var stop []string
	for _, target := range hooks[1].Targets() {
		stop = append(stop, target.Agent+"/"+target.Event)
	}
	if len(stop) != 2 || stop[0] != "claude/Stop" || stop[1] != "cursor/Stop" {
		t.Fatalf("resolved Stop targets = %v, want claude then cursor", stop)
	}
	if len(hooks[2].Targets()) != 0 {
		t.Fatal("a portable hook no manifest adopts must target nothing")
	}
	if err := Validate(got); err == nil {
		t.Fatal("Validate accepted a portable hook that no agent adopts")
	}
	if got[1].Name != "bare" || got[1].Hooks != nil {
		t.Fatalf("module without hooks = %+v", got[1])
	}
	if _, ok := mods[0].Hooks[1].(portableStub); !ok {
		t.Fatal("Resolve modified the caller's hooks")
	}
}
