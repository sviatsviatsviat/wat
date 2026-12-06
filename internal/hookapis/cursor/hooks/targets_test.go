package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/afteragentresponse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/afteragentthought"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/workspaceopen"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/aftershellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/aftertabfileedit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforetabfileread"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

// TestTargets covers every Cursor event package: its Target names the agent and
// the event, and decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "cursor", []hooktest.TargetCase{
		{Name: "afteragentresponse", Target: afteragentresponse.Target(), Event: afteragentresponse.Event{}, Hook: afteragentresponse.Hook{}},
		{Name: "afteragentthought", Target: afteragentthought.Target(), Event: afteragentthought.Event{}, Hook: afteragentthought.Hook{}},
		{Name: "stopevent", Target: stopevent.Target(), Event: stopevent.Event{}, Hook: stopevent.Hook{}},
		{Name: "subagentstart", Target: subagentstart.Target(), Event: subagentstart.Event{}, Hook: subagentstart.Hook{}},
		{Name: "subagentstop", Target: subagentstop.Target(), Event: subagentstop.Event{}, Hook: subagentstop.Hook{}},
		{Name: "precompact", Target: precompact.Target(), Event: precompact.Event{}, Hook: precompact.Hook{}},
		{Name: "beforesubmitprompt", Target: beforesubmitprompt.Target(), Event: beforesubmitprompt.Event{}, Hook: beforesubmitprompt.Hook{}},
		{Name: "sessionend", Target: sessionend.Target(), Event: sessionend.Event{}, Hook: sessionend.Hook{}},
		{Name: "sessionstart", Target: sessionstart.Target(), Event: sessionstart.Event{}, Hook: sessionstart.Hook{}},
		{Name: "workspaceopen", Target: workspaceopen.Target(), Event: workspaceopen.Event{}, Hook: workspaceopen.Hook{}},
		{Name: "afterfileedit", Target: afterfileedit.Target(), Event: afterfileedit.Event{}, Hook: afterfileedit.Hook{}},
		{Name: "aftermcpexecution", Target: aftermcpexecution.Target(), Event: aftermcpexecution.Event{}, Hook: aftermcpexecution.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "aftershellexecution", Target: aftershellexecution.Target(), Event: aftershellexecution.Event{}, Hook: aftershellexecution.Hook{}},
		{Name: "aftertabfileedit", Target: aftertabfileedit.Target(), Event: aftertabfileedit.Event{}, Hook: aftertabfileedit.Hook{}},
		{Name: "beforemcpexecution", Target: beforemcpexecution.Target(), Event: beforemcpexecution.Event{}, Hook: beforemcpexecution.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "beforereadfile", Target: beforereadfile.Target(), Event: beforereadfile.Event{}, Hook: beforereadfile.Hook{}},
		{Name: "beforeshellexecution", Target: beforeshellexecution.Target(), Event: beforeshellexecution.Event{}, Hook: beforeshellexecution.Hook{}},
		{Name: "beforetabfileread", Target: beforetabfileread.Target(), Event: beforetabfileread.Event{}, Hook: beforetabfileread.Hook{}},
		{Name: "posttooluse", Target: posttooluse.Target(), Event: posttooluse.Event{}, Hook: posttooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "posttoolusefailure", Target: posttoolusefailure.Target(), Event: posttoolusefailure.Event{}, Hook: posttoolusefailure.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "pretooluse", Target: pretooluse.Target(), Event: pretooluse.Event{}, Hook: pretooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
	})
}
