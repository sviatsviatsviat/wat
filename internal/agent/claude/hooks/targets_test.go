package hooks_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/taskcompleted"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/taskcreated"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/teammateidle"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/compact/postcompact"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/elicit/elicitation"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/elicit/elicitationresult"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptexpansion"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/setup"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopfailure"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/permissiondenied"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/permissionrequest"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolbatch"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/ui/messagedisplay"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/ui/notification"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/configchange"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/cwdchanged"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/filechanged"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/instructionsloaded"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/worktreecreate"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/workspace/worktreeremove"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// TestTargets covers every Claude Code event package: its Target names the agent and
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
		{"subagentstart", subagentstart.Target(), subagentstart.Event{}, subagentstart.Hook{}, ""},
		{"subagentstop", subagentstop.Target(), subagentstop.Event{}, subagentstop.Hook{}, ""},
		{"taskcompleted", taskcompleted.Target(), taskcompleted.Event{}, taskcompleted.Hook{}, ""},
		{"taskcreated", taskcreated.Target(), taskcreated.Event{}, taskcreated.Hook{}, ""},
		{"teammateidle", teammateidle.Target(), teammateidle.Event{}, teammateidle.Hook{}, ""},
		{"postcompact", postcompact.Target(), postcompact.Event{}, postcompact.Hook{}, ""},
		{"precompact", precompact.Target(), precompact.Event{}, precompact.Hook{}, ""},
		{"elicitation", elicitation.Target(), elicitation.Event{}, elicitation.Hook{}, ""},
		{"elicitationresult", elicitationresult.Target(), elicitationresult.Event{}, elicitationresult.Hook{}, ""},
		{"userpromptexpansion", userpromptexpansion.Target(), userpromptexpansion.Event{}, userpromptexpansion.Hook{}, ""},
		{"userpromptsubmit", userpromptsubmit.Target(), userpromptsubmit.Event{}, userpromptsubmit.Hook{}, ""},
		{"sessionend", sessionend.Target(), sessionend.Event{}, sessionend.Hook{}, ""},
		{"sessionstart", sessionstart.Target(), sessionstart.Event{}, sessionstart.Hook{}, ""},
		{"setup", setup.Target(), setup.Event{}, setup.Hook{}, ""},
		{"stopevent", stopevent.Target(), stopevent.Event{}, stopevent.Hook{}, ""},
		{"stopfailure", stopfailure.Target(), stopfailure.Event{}, stopfailure.Hook{}, ""},
		{"permissiondenied", permissiondenied.Target(), permissiondenied.Event{}, permissiondenied.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"permissionrequest", permissionrequest.Target(), permissionrequest.Event{}, permissionrequest.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"posttoolbatch", posttoolbatch.Target(), posttoolbatch.Event{}, posttoolbatch.Hook{}, ""},
		{"posttooluse", posttooluse.Target(), posttooluse.Event{}, posttooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"posttoolusefailure", posttoolusefailure.Target(), posttoolusefailure.Event{}, posttoolusefailure.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"pretooluse", pretooluse.Target(), pretooluse.Event{}, pretooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"messagedisplay", messagedisplay.Target(), messagedisplay.Event{}, messagedisplay.Hook{}, ""},
		{"notification", notification.Target(), notification.Event{}, notification.Hook{}, ""},
		{"configchange", configchange.Target(), configchange.Event{}, configchange.Hook{}, ""},
		{"cwdchanged", cwdchanged.Target(), cwdchanged.Event{}, cwdchanged.Hook{}, ""},
		{"filechanged", filechanged.Target(), filechanged.Event{}, filechanged.Hook{}, ""},
		{"instructionsloaded", instructionsloaded.Target(), instructionsloaded.Event{}, instructionsloaded.Hook{}, ""},
		{"worktreecreate", worktreecreate.Target(), worktreecreate.Event{}, worktreecreate.Hook{}, ""},
		{"worktreeremove", worktreeremove.Target(), worktreeremove.Event{}, worktreeremove.Hook{}, ""},
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.Agent != "claude" {
				t.Fatalf("Agent = %q, want %q", tt.got.Agent, "claude")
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
