package main

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	testAgent = "claude"
	testEvent = "Stop"
)

func TestParseHookCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    common.HookCommand
	}{
		{"plain", `/usr/bin/wat hook --agent claude --event PreToolUse`, common.HookCommand{Program: "/usr/bin/wat", Agent: testAgent, Event: "PreToolUse"}},
		{"quoted path with spaces", `"/opt/my wat/wat" hook --agent cursor --event stop`, common.HookCommand{Program: "/opt/my wat/wat", Agent: "cursor", Event: "stop"}},
		{"escaped path", `"/opt/\$HOME/wat" hook --agent claude --event Stop`, common.HookCommand{Program: "/opt/$HOME/wat", Agent: testAgent, Event: testEvent}},
		{"flags in any order", `wat hook --event Stop --agent claude`, common.HookCommand{Program: "wat", Agent: testAgent, Event: testEvent}},
		{"fail closed", `wat hook --agent claude --event Stop --fail-closed`, common.HookCommand{Program: "wat", Agent: testAgent, Event: testEvent}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseHookCommand(tt.command)
			if !ok || got != tt.want {
				t.Fatalf("parseHookCommand(%q) = %+v, %v, want %+v", tt.command, got, ok, tt.want)
			}
		})
	}
}

func TestParseHookCommand_rejects(t *testing.T) {
	for _, command := range []string{
		"",
		"/usr/bin/wat",
		"/usr/bin/wat check",
		"/usr/bin/wat hook --agent claude",
		"/usr/bin/wat hook --event Stop",
		"/usr/bin/wat hook --agent claude --event Stop --unknown",
		"/usr/bin/wat hook --agent claude --event Stop && echo",
		"/usr/bin/wat hook --help",
	} {
		if got, ok := parseHookCommand(command); ok {
			t.Fatalf("parseHookCommand(%q) = %+v, want no match", command, got)
		}
	}
}

func TestSplitCommandFields(t *testing.T) {
	got := splitCommandFields(`a "b c" 'd e' "f \"g\"" h\i`)
	want := []string{"a", "b c", "d e", `f "g"`, `h\i`}
	if !slices.Equal(got, want) {
		t.Fatalf("splitCommandFields = %q, want %q", got, want)
	}
}
