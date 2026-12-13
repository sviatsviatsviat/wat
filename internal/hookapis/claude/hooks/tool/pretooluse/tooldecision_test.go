package pretooluse

import "testing"

func TestToolDecision_EncodeFields(t *testing.T) {
	tests := []struct{ name, reason, want string }{
		{"with a reason", "sure?", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`},
		{"without a reason", "", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, exit, err := toolDecision{reason: tt.reason}.EncodeFields()
			if string(body) != tt.want || exit != 0 || err != nil {
				t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, tt.want)
			}
		})
	}
}

func TestToolDecision_MergeFields(t *testing.T) {
	merged, err := toolDecision{reason: "first"}.MergeFields(toolDecision{reason: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Fields.reason != "first\n\nsecond" {
		t.Fatalf("MergeFields = (%+v, %v), want both reasons joined", merged, err)
	}
}
