package claude

import (
	"strings"
	"testing"
)

func TestMarshalHookOutput(t *testing.T) {
	tests := []struct {
		name string
		fill func(top, hso map[string]any)
		want string
	}{
		{name: "empty outputs", fill: func(_, _ map[string]any) {}},
		{
			name: "top-level only",
			fill: func(top, _ map[string]any) { top["continue"], top["systemMessage"] = false, "stop" },
			want: `{"continue":false,"systemMessage":"stop"}`,
		},
		{
			name: "hook-specific output names the event",
			fill: func(_, hso map[string]any) { hso["additionalContext"] = "note" },
			want: `{"hookSpecificOutput":{"additionalContext":"note","hookEventName":"Notification"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code, err := marshalHookOutput("Notification", tt.fill)
			if string(out) != tt.want || code != 0 || err != nil {
				t.Fatalf("marshalHookOutput = (%s, %d, %v), want %s", out, code, err, tt.want)
			}
		})
	}
}

func TestMarshalHookOutput_emptyEventName(t *testing.T) {
	out, code, err := marshalHookOutput("", func(_, _ map[string]any) {})
	if out != nil || code != 0 || err == nil || !strings.Contains(err.Error(), "empty event name") {
		t.Fatalf("marshalHookOutput = (%s, %d, %v), want an empty event name error", out, code, err)
	}
}
