package event

import "testing"

func TestPermissionBuilders(t *testing.T) {
	ask := AskPermission("sure?").Fields
	if want := (permissionOutputFields{decision: decisionAsk, agentMessage: "sure?"}); ask != want {
		t.Errorf("AskPermission = %+v, want %+v", ask, want)
	}
	deny := DenyPermissionUserMessage("blocked").Fields
	if want := (permissionOutputFields{decision: decisionDeny, userMessage: "blocked"}); deny != want {
		t.Errorf("DenyPermissionUserMessage = %+v, want %+v", deny, want)
	}
}
