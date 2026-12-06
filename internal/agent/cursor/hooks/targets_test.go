package hooks_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/afteragentresponse"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/afteragentthought"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/workspaceopen"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftershellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftertabfileedit"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforetabfileread"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// TestTargets covers every Cursor event package: its Target names the agent and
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
		{"afteragentresponse", afteragentresponse.Target(), afteragentresponse.Event{}, afteragentresponse.Hook{}, ""},
		{"afteragentthought", afteragentthought.Target(), afteragentthought.Event{}, afteragentthought.Hook{}, ""},
		{"stopevent", stopevent.Target(), stopevent.Event{}, stopevent.Hook{}, ""},
		{"subagentstart", subagentstart.Target(), subagentstart.Event{}, subagentstart.Hook{}, ""},
		{"subagentstop", subagentstop.Target(), subagentstop.Event{}, subagentstop.Hook{}, ""},
		{"precompact", precompact.Target(), precompact.Event{}, precompact.Hook{}, ""},
		{"beforesubmitprompt", beforesubmitprompt.Target(), beforesubmitprompt.Event{}, beforesubmitprompt.Hook{}, ""},
		{"sessionend", sessionend.Target(), sessionend.Event{}, sessionend.Hook{}, ""},
		{"sessionstart", sessionstart.Target(), sessionstart.Event{}, sessionstart.Hook{}, ""},
		{"workspaceopen", workspaceopen.Target(), workspaceopen.Event{}, workspaceopen.Hook{}, ""},
		{"afterfileedit", afterfileedit.Target(), afterfileedit.Event{}, afterfileedit.Hook{}, ""},
		{"aftermcpexecution", aftermcpexecution.Target(), aftermcpexecution.Event{}, aftermcpexecution.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"aftershellexecution", aftershellexecution.Target(), aftershellexecution.Event{}, aftershellexecution.Hook{}, ""},
		{"aftertabfileedit", aftertabfileedit.Target(), aftertabfileedit.Event{}, aftertabfileedit.Hook{}, ""},
		{"beforemcpexecution", beforemcpexecution.Target(), beforemcpexecution.Event{}, beforemcpexecution.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"beforereadfile", beforereadfile.Target(), beforereadfile.Event{}, beforereadfile.Hook{}, ""},
		{"beforeshellexecution", beforeshellexecution.Target(), beforeshellexecution.Event{}, beforeshellexecution.Hook{}, ""},
		{"beforetabfileread", beforetabfileread.Target(), beforetabfileread.Event{}, beforetabfileread.Hook{}, ""},
		{"posttooluse", posttooluse.Target(), posttooluse.Event{}, posttooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"posttoolusefailure", posttoolusefailure.Target(), posttoolusefailure.Event{}, posttoolusefailure.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{"pretooluse", pretooluse.Target(), pretooluse.Event{}, pretooluse.Hook{}, `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.Agent != "cursor" {
				t.Fatalf("Agent = %q, want %q", tt.got.Agent, "cursor")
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
