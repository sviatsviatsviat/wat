package cursor

import (
	"testing"
)

func TestEncodePermissionOutput(t *testing.T) {
	const want = `{"agent_message":"agent","permission":"ask","user_message":"user"}`
	body, exit, err := encodePermissionOutput(&PermissionOutput{decision: decisionAsk, userMessage: "user", agentMessage: "agent"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodePermissionOutput = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergePermissionOutputs(t *testing.T) {
	ask := func(message string) PermissionOutput {
		return PermissionOutput{decision: decisionAsk, agentMessage: message}
	}
	deny := func(message string) PermissionOutput {
		return PermissionOutput{decision: decisionDeny, userMessage: message}
	}
	tests := []struct {
		name                string
		first, second, want PermissionOutput
	}{
		{name: "asks join", first: ask("first"), second: ask("second"), want: ask("first\n\nsecond")},
		{name: "deny beats ask", first: ask("confirm"), second: deny("blocked"), want: deny("blocked")},
		{name: "the later user message wins", first: deny("a"), second: deny("b"), want: deny("b")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mergePermissionOutputs(&tt.first, &tt.second); *got != tt.want {
				t.Fatalf("mergePermissionOutputs = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStopsAtDenial(t *testing.T) {
	for decision, want := range map[permissionDecision]bool{decisionAsk: false, decisionDeny: true} {
		if got := stopsAtDenial(&PermissionOutput{decision: decision}); got != want {
			t.Errorf("%s: stopsAtDenial = %t, want %t", decision, got, want)
		}
	}
}
