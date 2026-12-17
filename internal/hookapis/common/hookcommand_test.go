package common

import "testing"

const testAgentClaude = "claude"

func TestHookCommand_managedFor(t *testing.T) {
	const watAbs = "/usr/local/bin/wat"
	tests := []struct {
		name    string
		command HookCommand
		agent   string
		want    bool
	}{
		{"same path", HookCommand{Program: watAbs, Agent: testAgentClaude}, testAgentClaude, true},
		{"path with spaces", HookCommand{Program: `C:\Program Files\wat\wat.exe`, Agent: testAgentClaude}, testAgentClaude, true},
		{"basename with exe suffix", HookCommand{Program: "Wat.EXE", Agent: testAgentClaude}, testAgentClaude, true},
		{"other directory", HookCommand{Program: "/other/wat", Agent: testAgentClaude}, testAgentClaude, true},
		{"other agent", HookCommand{Program: watAbs, Agent: testAgentClaude}, "cursor", false},
		{"other program", HookCommand{Program: "/usr/bin/hook", Agent: testAgentClaude}, testAgentClaude, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.command.managedFor(tt.agent, watAbs); got != tt.want {
				t.Fatalf("managedFor = %v, want %v", got, tt.want)
			}
		})
	}
}
