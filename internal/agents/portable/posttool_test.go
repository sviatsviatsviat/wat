package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func TestPostToolTarget(t *testing.T) {
	got := portable.PostToolTarget()
	if got.Agent != agentPortable || got.Event != "PostTool" {
		t.Fatalf("PostToolTarget = %+v", got)
	}
}

func TestInform(t *testing.T) {
	if got := portable.Inform("look"); got.Message != "look" {
		t.Fatalf("Inform = %+v", got)
	}
}
