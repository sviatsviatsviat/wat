package hooks_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

// TestTargets covers every Cursor event package: its Target names the agent and
// decodes a minimal payload into the package's own Event type.
func TestTargets(t *testing.T) {
	hooktest.AssertTargets(t, "cursor",
		stopevent.Event{},
		subagentstop.Event{},
		beforemcpexecution.Event{},
		beforereadfile.Event{},
		beforeshellexecution.Event{},
		pretooluse.Event{},
	)
}
