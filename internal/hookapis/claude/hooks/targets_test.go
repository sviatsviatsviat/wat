package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
)

// TestTargets covers every Claude Code event package: its Target names the agent and
// decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "claude",
		subagentstart.Event{},
		subagentstop.Event{},
		precompact.Event{},
		userpromptsubmit.Event{},
		sessionend.Event{},
		sessionstart.Event{},
		stopevent.Event{},
		posttooluse.Event{},
		posttoolusefailure.Event{},
		pretooluse.Event{},
	)
}
