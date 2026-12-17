package event

import "testing"

func TestPermissionOutput_Stop(t *testing.T) {
	for decision, want := range map[PermissionDecision]bool{decisionAsk: false, decisionDeny: true} {
		out := permissionOutputFields{decision: decision}.response()
		if out.Stop() != want || out.IsZero() {
			t.Errorf("%s: Stop = %t, IsZero = %t, want %t and false", decision, out.Stop(), out.IsZero(), want)
		}
	}
}
