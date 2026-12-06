package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/taskcompleted"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/taskcreated"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/teammateidle"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/compact/postcompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/elicit/elicitation"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/elicit/elicitationresult"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/prompt/userpromptexpansion"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/setup"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopfailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/permissiondenied"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/permissionrequest"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttoolbatch"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/ui/messagedisplay"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/ui/notification"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/configchange"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/cwdchanged"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/filechanged"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/instructionsloaded"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/worktreecreate"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/worktreeremove"
)

// TestTargets covers every Claude Code event package: its Target names the agent and
// the event, and decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "claude", []hooktest.TargetCase{
		{Name: "subagentstart", Target: subagentstart.Target(), Event: subagentstart.Event{}, Hook: subagentstart.Hook{}},
		{Name: "subagentstop", Target: subagentstop.Target(), Event: subagentstop.Event{}, Hook: subagentstop.Hook{}},
		{Name: "taskcompleted", Target: taskcompleted.Target(), Event: taskcompleted.Event{}, Hook: taskcompleted.Hook{}},
		{Name: "taskcreated", Target: taskcreated.Target(), Event: taskcreated.Event{}, Hook: taskcreated.Hook{}},
		{Name: "teammateidle", Target: teammateidle.Target(), Event: teammateidle.Event{}, Hook: teammateidle.Hook{}},
		{Name: "postcompact", Target: postcompact.Target(), Event: postcompact.Event{}, Hook: postcompact.Hook{}},
		{Name: "precompact", Target: precompact.Target(), Event: precompact.Event{}, Hook: precompact.Hook{}},
		{Name: "elicitation", Target: elicitation.Target(), Event: elicitation.Event{}, Hook: elicitation.Hook{}},
		{Name: "elicitationresult", Target: elicitationresult.Target(), Event: elicitationresult.Event{}, Hook: elicitationresult.Hook{}},
		{Name: "userpromptexpansion", Target: userpromptexpansion.Target(), Event: userpromptexpansion.Event{}, Hook: userpromptexpansion.Hook{}},
		{Name: "userpromptsubmit", Target: userpromptsubmit.Target(), Event: userpromptsubmit.Event{}, Hook: userpromptsubmit.Hook{}},
		{Name: "sessionend", Target: sessionend.Target(), Event: sessionend.Event{}, Hook: sessionend.Hook{}},
		{Name: "sessionstart", Target: sessionstart.Target(), Event: sessionstart.Event{}, Hook: sessionstart.Hook{}},
		{Name: "setup", Target: setup.Target(), Event: setup.Event{}, Hook: setup.Hook{}},
		{Name: "stopevent", Target: stopevent.Target(), Event: stopevent.Event{}, Hook: stopevent.Hook{}},
		{Name: "stopfailure", Target: stopfailure.Target(), Event: stopfailure.Event{}, Hook: stopfailure.Hook{}},
		{Name: "permissiondenied", Target: permissiondenied.Target(), Event: permissiondenied.Event{}, Hook: permissiondenied.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "permissionrequest", Target: permissionrequest.Target(), Event: permissionrequest.Event{}, Hook: permissionrequest.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "posttoolbatch", Target: posttoolbatch.Target(), Event: posttoolbatch.Event{}, Hook: posttoolbatch.Hook{}},
		{Name: "posttooluse", Target: posttooluse.Target(), Event: posttooluse.Event{}, Hook: posttooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "posttoolusefailure", Target: posttoolusefailure.Target(), Event: posttoolusefailure.Event{}, Hook: posttoolusefailure.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "pretooluse", Target: pretooluse.Target(), Event: pretooluse.Event{}, Hook: pretooluse.Hook{}, Extra: `,"tool_name":"Bash","tool_input":{"command":"ls"}`},
		{Name: "messagedisplay", Target: messagedisplay.Target(), Event: messagedisplay.Event{}, Hook: messagedisplay.Hook{}},
		{Name: "notification", Target: notification.Target(), Event: notification.Event{}, Hook: notification.Hook{}},
		{Name: "configchange", Target: configchange.Target(), Event: configchange.Event{}, Hook: configchange.Hook{}},
		{Name: "cwdchanged", Target: cwdchanged.Target(), Event: cwdchanged.Event{}, Hook: cwdchanged.Hook{}},
		{Name: "filechanged", Target: filechanged.Target(), Event: filechanged.Event{}, Hook: filechanged.Hook{}},
		{Name: "instructionsloaded", Target: instructionsloaded.Target(), Event: instructionsloaded.Event{}, Hook: instructionsloaded.Hook{}},
		{Name: "worktreecreate", Target: worktreecreate.Target(), Event: worktreecreate.Event{}, Hook: worktreecreate.Hook{}},
		{Name: "worktreeremove", Target: worktreeremove.Target(), Event: worktreeremove.Event{}, Hook: worktreeremove.Hook{}},
	})
}
