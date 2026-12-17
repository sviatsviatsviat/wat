package cursor

import (
	"testing"
)

func TestPermissionBuilders(t *testing.T) {
	ask := AskPermission("sure?")
	if want := (PermissionOutput{decision: decisionAsk, agentMessage: "sure?"}); *ask != want {
		t.Errorf("AskPermission = %+v, want %+v", ask, want)
	}
	deny := DenyPermissionUserMessage("blocked")
	if want := (PermissionOutput{decision: decisionDeny, userMessage: "blocked"}); *deny != want {
		t.Errorf("DenyPermissionUserMessage = %+v, want %+v", deny, want)
	}
}
