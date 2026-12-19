package cursor

import "testing"

func TestEncodeAdditionalContext(t *testing.T) {
	tests := map[string]string{"look": `{"additional_context":"look"}`, "": ""}
	for message, want := range tests {
		if body, _, err := encodeAdditionalContext(PostToolUse.Output(message)); string(body) != want || err != nil {
			t.Errorf("encodeAdditionalContext(%q) = %s, %v, want %q", message, body, err, want)
		}
	}
}
