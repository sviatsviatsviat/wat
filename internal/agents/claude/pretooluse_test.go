package claude

import "testing"

func TestEncodeAsk(t *testing.T) {
	tests := []struct{ name, reason, want string }{
		{"with a reason", "sure?", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`},
		{"without a reason", "", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, exit, err := encodeAsk(PreToolUse.Output(tt.reason))
			if string(body) != tt.want || exit != 0 || err != nil {
				t.Fatalf("encodeAsk = (%s, %d, %v), want %s", body, exit, err, tt.want)
			}
		})
	}
}
