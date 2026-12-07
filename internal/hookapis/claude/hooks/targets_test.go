package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
)

// TestTargets covers every Claude Code event package: its Target names the agent and
// decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "claude",
		subagentstop.Event{},
		stopevent.Event{},
		pretooluse.Event{},
	)
}
