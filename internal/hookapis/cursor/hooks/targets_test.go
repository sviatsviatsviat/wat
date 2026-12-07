package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

// TestTargets covers every Cursor event package: its Target names the agent and
// decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "cursor",
		stopevent.Event{},
		subagentstart.Event{},
		subagentstop.Event{},
		precompact.Event{},
		beforesubmitprompt.Event{},
		sessionend.Event{},
		sessionstart.Event{},
		afterfileedit.Event{},
		aftermcpexecution.Event{},
		beforemcpexecution.Event{},
		beforereadfile.Event{},
		beforeshellexecution.Event{},
		posttooluse.Event{},
		posttoolusefailure.Event{},
		pretooluse.Event{},
	)
}
