package claude

import "testing"

func TestEncodeAdditionalContext(t *testing.T) {
	// An empty message is silent.
	for message, want := range map[string]string{"look": `{"hookSpecificOutput":{"additionalContext":"look","hookEventName":"PostToolUse"}}`, "": ""} {
		body, exit, err := encodeAdditionalContext(PostToolUse.Output(message))
		if string(body) != want || exit != 0 || err != nil {
			t.Errorf("encodeAdditionalContext(%q) = (%s, %d, %v), want %q", message, body, exit, err, want)
		}
	}
}
