package copilot

import "testing"

func TestEncodeAdditionalContext(t *testing.T) {
	body, exit, err := encodeAdditionalContext(PostToolUse.Output("look"))
	if want := `{"additionalContext":"look"}`; string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeAdditionalContext = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestEncodeAdditionalContext_emptyIsSilent(t *testing.T) {
	if body, _, err := encodeAdditionalContext(PostToolUse.Output("")); body != nil || err != nil {
		t.Fatalf("encodeAdditionalContext = (%s, %v), want no output", body, err)
	}
}
