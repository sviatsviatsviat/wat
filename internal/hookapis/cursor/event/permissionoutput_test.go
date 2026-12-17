package event

import "testing"

func TestPermissionOutput_Stop(t *testing.T) {
	for decision, want := range map[PermissionDecision]bool{decisionAsk: false, decisionDeny: true} {
		out := permissionOutputFields{decision: decision}.response()
		if out.Stop() != want {
			t.Errorf("%s: Stop = %t, want %t", decision, out.Stop(), want)
		}
	}
}
