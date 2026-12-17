package copilot

import "testing"

func TestEncodeAgentStop(t *testing.T) {
	tests := []struct{ name, reason, want string }{
		{"with a reason", "run the tests", `{"decision":"block","reason":"run the tests"}`},
		{"without a reason", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, exit, err := encodeAgentStop(AgentStop.Output(tt.reason))
			if string(body) != tt.want || exit != 0 || err != nil {
				t.Fatalf("encodeAgentStop = (%s, %d, %v), want %q", body, exit, err, tt.want)
			}
		})
	}
}
