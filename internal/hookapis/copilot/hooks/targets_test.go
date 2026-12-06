package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/errors/erroroccurred"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/prompt/userprompttransformed"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/permissionrequest"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/ui/notification"
)

// TestTargets covers every GitHub Copilot event package: its Target names the agent and
// the event, and decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "copilot", []hooktest.TargetCase{
		{Name: "agentstop", Target: agentstop.Target(), Event: agentstop.Event{}, Hook: agentstop.Hook{}},
		{Name: "subagentstart", Target: subagentstart.Target(), Event: subagentstart.Event{}, Hook: subagentstart.Hook{}},
		{Name: "subagentstop", Target: subagentstop.Target(), Event: subagentstop.Event{}, Hook: subagentstop.Hook{}},
		{Name: "precompact", Target: precompact.Target(), Event: precompact.Event{}, Hook: precompact.Hook{}},
		{Name: "erroroccurred", Target: erroroccurred.Target(), Event: erroroccurred.Event{}, Hook: erroroccurred.Hook{}},
		{Name: "userpromptsubmitted", Target: userpromptsubmitted.Target(), Event: userpromptsubmitted.Event{}, Hook: userpromptsubmitted.Hook{}},
		{Name: "userprompttransformed", Target: userprompttransformed.Target(), Event: userprompttransformed.Event{}, Hook: userprompttransformed.Hook{}},
		{Name: "sessionend", Target: sessionend.Target(), Event: sessionend.Event{}, Hook: sessionend.Hook{}},
		{Name: "sessionstart", Target: sessionstart.Target(), Event: sessionstart.Event{}, Hook: sessionstart.Hook{}},
		{Name: "permissionrequest", Target: permissionrequest.Target(), Event: permissionrequest.Event{}, Hook: permissionrequest.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "posttooluse", Target: posttooluse.Target(), Event: posttooluse.Event{}, Hook: posttooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "posttoolusefailure", Target: posttoolusefailure.Target(), Event: posttoolusefailure.Event{}, Hook: posttoolusefailure.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "pretooluse", Target: pretooluse.Target(), Event: pretooluse.Event{}, Hook: pretooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "notification", Target: notification.Target(), Event: notification.Event{}, Hook: notification.Hook{}},
	})
}
