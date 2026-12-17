package copilot

import "testing"

func TestEncodeToolPermission(t *testing.T) {
	const want = `{"permission_decision":"ask","permission_decision_reason":"sure?"}`
	body, exit, err := encodeToolPermission(PreToolUse.Output("sure?"))
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeToolPermission = (%s, %d, %v), want %s", body, exit, err, want)
	}
}
