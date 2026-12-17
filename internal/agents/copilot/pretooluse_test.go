package copilot

import (
	"testing"
)

func TestEncodeToolPermission(t *testing.T) {
	const want = `{"permission_decision":"ask","permission_decision_reason":"sure?"}`
	body, exit, err := encodeToolPermission(&PreToolUseOutput{reason: "sure?"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeToolPermission = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergeToolPermissions(t *testing.T) {
	got := mergeToolPermissions(&PreToolUseOutput{reason: "first"}, &PreToolUseOutput{reason: "second"})
	if got.reason != "first\n\nsecond" {
		t.Fatalf("mergeToolPermissions = %+v, want both texts joined", got)
	}
}
