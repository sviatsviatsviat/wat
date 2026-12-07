package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
)

// TestTargets covers every GitHub Copilot event package: its Target names the agent and
// decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "copilot",
		agentstop.Event{},
		subagentstart.Event{},
		subagentstop.Event{},
		precompact.Event{},
		userpromptsubmitted.Event{},
		sessionend.Event{},
		sessionstart.Event{},
		posttooluse.Event{},
		posttoolusefailure.Event{},
		pretooluse.Event{},
	)
}
