package portable

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/posttool"
	"github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/portable/precompact"
	"github.com/sviatsviatsviat/wat/internal/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionend"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

// otherPortable is a portable hook of an event this agent does not know.
type otherPortable struct{}

func (otherPortable) Targets() []hookkit.Target { return nil }
func (otherPortable) Invoke(context.Context, module.Env, hookkit.Target, hookkit.Event) (hookkit.Output, error) {
	return nil, nil
}
func (otherPortable) PortableEvent() string { return "Other" }

func TestManifest_adoptsEveryPortableEventForItsAgent(t *testing.T) {
	for _, h := range []module.PortableHook{
		sessionstart.Hook{},
		sessionend.Hook{},
		userprompt.Hook{},
		pretool.Hook{},
		posttool.Hook{},
		posttoolfailure.Hook{},
		subagentstart.Hook{},
		subagentstop.Hook{},
		stop.Hook{},
		precompact.Hook{},
	} {
		t.Run(h.PortableEvent(), func(t *testing.T) {
			native, ok := Manifest().Adopt(h)
			if !ok {
				t.Fatalf("Adopt(%T) = false, want the agent's native hook", h)
			}
			targets := native.Targets()
			if len(targets) == 0 {
				t.Fatal("the adopted hook targets nothing")
			}
			for _, target := range targets {
				if target.Agent != "copilot" {
					t.Fatalf("target %+v is not of agent copilot", target)
				}
			}
		})
	}
}

func TestManifest_rejectsAnUnknownPortableHook(t *testing.T) {
	if native, ok := Manifest().Adopt(otherPortable{}); ok || native != nil {
		t.Fatalf("Adopt = (%v, %v), want (nil, false)", native, ok)
	}
}
