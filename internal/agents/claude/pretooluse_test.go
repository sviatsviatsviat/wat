package claude

import "testing"

func TestEncodeAsk(t *testing.T) {
	tests := []struct{ name, reason, want string }{
		{"with a reason", "sure?", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`},
		{"without a reason", "", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, exit, err := encodeAsk(&PreToolUseOutput{reason: tt.reason})
			if string(body) != tt.want || exit != 0 || err != nil {
				t.Fatalf("encodeAsk = (%s, %d, %v), want %s", body, exit, err, tt.want)
			}
		})
	}
}

func TestMergeAsks(t *testing.T) {
	got := mergeAsks(&PreToolUseOutput{reason: "first"}, &PreToolUseOutput{reason: "second"})
	if got.reason != "first\n\nsecond" {
		t.Fatalf("mergeAsks = %+v, want both reasons joined", got)
	}
}
