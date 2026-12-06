package hooks_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/errors/erroroccurred"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userprompttransformed"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/permissionrequest"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/ui/notification"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// TestTargets covers every GitHub Copilot event package: its Target names the agent and
// the event, and decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	tests := []struct {
		name  string
		got   hookkit.Target
		event hookkit.Event
		hook  module.Hook
		// extra holds the fields besides hook_event_name that the event's decoder requires.
		extra string
	}{
		{"agentstop", agentstop.Target(), agentstop.Event{}, agentstop.Hook{}, ""},
		{"subagentstart", subagentstart.Target(), subagentstart.Event{}, subagentstart.Hook{}, ""},
		{"subagentstop", subagentstop.Target(), subagentstop.Event{}, subagentstop.Hook{}, ""},
		{"precompact", precompact.Target(), precompact.Event{}, precompact.Hook{}, ""},
		{"erroroccurred", erroroccurred.Target(), erroroccurred.Event{}, erroroccurred.Hook{}, ""},
		{"userpromptsubmitted", userpromptsubmitted.Target(), userpromptsubmitted.Event{}, userpromptsubmitted.Hook{}, ""},
		{"userprompttransformed", userprompttransformed.Target(), userprompttransformed.Event{}, userprompttransformed.Hook{}, ""},
		{"sessionend", sessionend.Target(), sessionend.Event{}, sessionend.Hook{}, ""},
		{"sessionstart", sessionstart.Target(), sessionstart.Event{}, sessionstart.Hook{}, ""},
		{"permissionrequest", permissionrequest.Target(), permissionrequest.Event{}, permissionrequest.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"posttooluse", posttooluse.Target(), posttooluse.Event{}, posttooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"posttoolusefailure", posttoolusefailure.Target(), posttoolusefailure.Event{}, posttoolusefailure.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"pretooluse", pretooluse.Target(), pretooluse.Event{}, pretooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"notification", notification.Target(), notification.Event{}, notification.Hook{}, ""},
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.Agent != "copilot" {
				t.Fatalf("Agent = %q, want %q", tt.got.Agent, "copilot")
			}
			if want := tt.event.EventName(); tt.got.Event != want {
				t.Fatalf("Event = %q, want %q", tt.got.Event, want)
			}
			if seen[tt.got.Event] {
				t.Fatalf("event %q is the target of two packages", tt.got.Event)
			}
			seen[tt.got.Event] = true
			if ts := tt.hook.Targets(); len(ts) != 1 || ts[0].Agent != tt.got.Agent || ts[0].Event != tt.got.Event {
				t.Fatalf("Hook.Targets = %+v, want only %+v", ts, tt.got)
			}
			if tt.got.Decode == nil {
				t.Fatal("Decode is nil")
			}
			payload := fmt.Sprintf(`{"hook_event_name":%q%s}`, tt.got.Event, tt.extra)
			ev, err := tt.got.Decode([]byte(payload))
			if err != nil {
				t.Fatalf("Decode(%s): %v", payload, err)
			}
			if reflect.TypeOf(ev) != reflect.TypeOf(tt.event) {
				t.Fatalf("Decode returned %T, want %T", ev, tt.event)
			}
			if ev.EventName() != tt.got.Event {
				t.Fatalf("decoded EventName = %q, want %q", ev.EventName(), tt.got.Event)
			}
		})
	}
}
