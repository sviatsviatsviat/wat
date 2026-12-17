package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func TestStopTarget(t *testing.T) {
	got := portable.StopTarget()
	if got.Agent != agentPortable || got.Event != "Stop" {
		t.Fatalf("StopTarget = %+v", got)
	}
}
