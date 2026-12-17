package common

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestAgentInstaller_install(t *testing.T) {
	const current = `{"type":"command","command":"\"/usr/bin/wat\" hook --agent alpha --event preToolUse"}`
	tests := []struct {
		name, file, want string
		enabled          bool
	}{
		{name: "create config", enabled: true, want: `{"version":1,"hooks":{"preToolUse":[` + current + `]}}`},
		{name: "absent config without hooks"},
		{
			name: "replace managed entries and keep other keys and commands", enabled: true,
			file: `{"extra":"a && b","version":2,"hooks":{"preToolUse":[` + current + `,{"command":"echo keep"}],"stop":[{"command":"wat hook --agent alpha --event stop"},{"command":"echo stop"}]}}`,
			want: `{"extra":"a && b","version":2,"hooks":{"preToolUse":[{"command":"echo keep"},` + current + `],"stop":[{"command":"echo stop"}]}}`,
		},
		{
			name: "remove entries when hooks are disabled",
			file: `{"version":1,"hooks":{"preToolUse":[` + current + `]}}`,
			want: `{"version":1,"hooks":{}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installer := testAgentInstaller()
			root := t.TempDir()
			path := filepath.Join(root, "alpha", "hooks.json")
			var written []byte
			call := InstallCall{
				Root: root, WatPath: testWat, GetHooks: hooksOfTestAgent(), ParseHookCommand: parseTestCommand,
				Stat: func(string) (os.FileInfo, error) { return nil, configError(tt.file) },
				ReadFile: func(pathRead string) ([]byte, error) {
					if pathRead != path {
						t.Fatalf("read %q, want %q", pathRead, path)
					}
					return []byte(tt.file), configError(tt.file)
				},
				MkdirAll: func(string, os.FileMode) error { return nil },
				WriteFile: func(pathWritten string, data []byte, _ os.FileMode) error {
					if pathWritten != path {
						t.Fatalf("wrote %q, want %q", pathWritten, path)
					}
					written = data
					return nil
				},
			}
			if tt.enabled {
				call.GetHooks = hooksOfTestAgent(testHook, testHook)
			}
			if err := installer.install(call); err != nil {
				t.Fatal(err)
			}
			if tt.want == "" {
				if written != nil {
					t.Fatalf("wrote %q for an absent config without hooks", written)
				}
				return
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, written); err != nil || compact.String() != tt.want {
				t.Fatalf("wrote %s, err = %v, want %s", written, err, tt.want)
			}
		})
	}
}

func TestAgentInstaller_installLeavesMalformedConfigUntouched(t *testing.T) {
	installer := testAgentInstaller()
	root := t.TempDir()
	path := filepath.Join(root, installer.config.Path)
	err := installer.install(InstallCall{
		Root: root, WatPath: testWat, GetHooks: hooksOfTestAgent(testHook), ParseHookCommand: parseTestCommand,
		ReadFile: func(string) ([]byte, error) { return []byte(`{"hooks":`), nil },
		WriteFile: func(string, []byte, os.FileMode) error {
			t.Fatal("wrote a malformed config")
			return nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "parse "+path) {
		t.Fatalf("install = %v, want a parse error for %s", err, path)
	}
}

var testHook = hooks.Hook{Target: hooks.Target{Agent: testAgent, Event: testEvent}}

func hooksOfTestAgent(hs ...hooks.Hook) func(string) []hooks.Hook {
	return func(agent string) []hooks.Hook {
		if agent != testAgent {
			return nil
		}
		return hs
	}
}

func testAgentInstaller() agentInstaller {
	return agentInstaller{agent: testAgent, config: FlatHookConfig{File: "alpha/hooks.json"}.HookConfig()}
}

func configError(contents string) error {
	if contents == "" {
		return os.ErrNotExist
	}
	return nil
}

func TestWatHookCommand_alwaysQuotesThePath(t *testing.T) {
	watAbs := filepath.Join("C:", "Program Files", "wat", "wat.exe")
	got := watHookCommand(watAbs, "claude", "PreToolUse")
	if !strings.HasPrefix(got, `"`) || !strings.Contains(got, `" hook --agent claude --event PreToolUse`) {
		t.Fatalf("watHookCommand = %q", got)
	}
	plain := watHookCommand(`/usr/bin/wat`, "cursor", "sessionStart")
	if plain != `"/usr/bin/wat" hook --agent cursor --event sessionStart` {
		t.Fatalf("plain watHookCommand = %q", plain)
	}
}

func TestWatHookCommand_escapesShellMetacharacters(t *testing.T) {
	tests := []struct {
		name   string
		watAbs string
		want   string
	}{
		{
			name:   "dollar",
			watAbs: `/opt/$HOME/wat`,
			want:   `"/opt/\$HOME/wat" hook --agent claude --event PreToolUse`,
		},
		{
			name:   "backticks",
			watAbs: "/tmp/wat`id`.bin",
			want:   "\"/tmp/wat\\`id\\`.bin\" hook --agent claude --event PreToolUse",
		},
		{
			name:   "windows backslashes",
			watAbs: `C:\Tools\wat\wat.exe`,
			want:   `"C:\\Tools\\wat\\wat.exe" hook --agent claude --event PreToolUse`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := watHookCommand(tt.watAbs, "claude", "PreToolUse")
			if got != tt.want {
				t.Fatalf("watHookCommand = %q, want %q", got, tt.want)
			}
		})
	}
}
