package event

import "testing"

func TestPermissionOutputFields_EncodeFields(t *testing.T) {
	const want = `{"agent_message":"agent","permission":"ask","user_message":"user"}`
	body, exit, err := permissionOutputFields{decision: decisionAsk, userMessage: "user", agentMessage: "agent"}.EncodeFields()
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestPermissionOutputFields_MergeFields(t *testing.T) {
	ask := func(message string) permissionOutputFields {
		return permissionOutputFields{decision: decisionAsk, agentMessage: message}
	}
	deny := func(message string) permissionOutputFields {
		return permissionOutputFields{decision: decisionDeny, userMessage: message}
	}
	tests := []struct {
		name                string
		first, second, want permissionOutputFields
	}{
		{name: "asks join", first: ask("first"), second: ask("second"), want: ask("first\n\nsecond")},
		{name: "deny beats ask", first: ask("confirm"), second: deny("blocked"), want: deny("blocked")},
		{name: "the later user message wins", first: deny("a"), second: deny("b"), want: deny("b")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, err := tt.first.MergeFields(tt.second)
			if got, ok := merged.(*PermissionOutput); err != nil || !ok || got.Fields != tt.want {
				t.Fatalf("MergeFields = (%+v, %v), want %+v", merged, err, tt.want)
			}
		})
	}
}
