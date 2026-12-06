package portable_test

import (
	"fmt"
	"testing"

	claude "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilot "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursor "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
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
type otherPortable struct{ adapt.Unresolved }

func TestAgentManifests(t *testing.T) {
	hooks := []module.Hook{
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
	}
	for agent, manifest := range map[string]module.Manifest{
		"claude":  claude.Manifest(),
		"copilot": copilot.Manifest(),
		"cursor":  cursor.Manifest(),
	} {
		t.Run(agent, func(t *testing.T) {
			for _, h := range hooks {
				t.Run(fmt.Sprintf("%T", h), func(t *testing.T) {
					native, ok := manifest.Adopt(h)
					if !ok {
						t.Fatalf("Adopt(%T) = false, want the agent's native hook", h)
					}
					targets := native.Targets()
					if len(targets) == 0 {
						t.Fatal("the adopted hook targets nothing")
					}
					for _, target := range targets {
						if target.Agent != agent {
							t.Fatalf("target %+v belongs to the wrong agent, want %q", target, agent)
						}
					}
				})
			}
			if native, ok := manifest.Adopt(otherPortable{}); ok || native != nil {
				t.Fatalf("Adopt of unknown hook = (%v, %v), want (nil, false)", native, ok)
			}
		})
	}
}

func TestAdapterMissingConstructor(t *testing.T) {
	native, ok := (portable.Adapter{}).Adopt(pretool.Hook{})
	if native != nil || ok {
		t.Fatalf("Adopt() = (%v, %t), want (nil, false)", native, ok)
	}
}
