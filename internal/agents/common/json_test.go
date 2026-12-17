package common

import (
	"encoding/json"
	"testing"
)

func TestCloneBytes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"a":1}`)
	got := CloneBytes(raw)
	if string(got) != string(raw) {
		t.Fatalf("CloneBytes() = %q, want %q", got, raw)
	}
	got[0] = '['
	if raw[0] == '[' {
		t.Fatal("CloneBytes must not alias input")
	}
	if CloneBytes(nil) != nil {
		t.Fatal("CloneBytes(nil) should be nil")
	}
}

func TestRawObjectField(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"tool_input":{"command":"ls"},"other":null,"duration":0}`)
	got := rawObjectField(raw, "tool_input")
	if string(got) != `{"command":"ls"}` {
		t.Fatalf("rawObjectField = %q", got)
	}
	if rawObjectField(raw, "missing") != nil {
		t.Fatal("missing field should be nil")
	}
	if rawObjectField(raw, "other") != nil {
		t.Fatal("null field should be nil")
	}
	if got := rawObjectField(raw, "duration"); string(got) != "0" {
		t.Fatalf("explicit zero field = %q, want 0", got)
	}
}

func TestEncodeStringField(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, value, want string
	}{
		{name: "set", value: "go on", want: `{"user_message":"go on"}`},
		{name: "empty is silent", value: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body, exit, err := EncodeStringField("user_message", tt.value)
			if err != nil || exit != 0 {
				t.Fatalf("EncodeStringField() exit = %d, err = %v, want 0, nil", exit, err)
			}
			if string(body) != tt.want {
				t.Fatalf("EncodeStringField() = %q, want %q", body, tt.want)
			}
		})
	}
}
