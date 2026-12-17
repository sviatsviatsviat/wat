package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

const agentPortable = "portable"

func TestPreToolTarget(t *testing.T) {
	got := portable.PreToolTarget()
	if got.Agent != agentPortable || got.Event != "PreTool" {
		t.Fatalf("PreToolTarget = %+v", got)
	}
}
