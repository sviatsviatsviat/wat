package install

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestAgentInstaller_install(t *testing.T) {
	const current = `"\"/usr/bin/wat\" hook --agent alpha --event preToolUse"`
	tests := []struct {
		name, file, want string
		enabled          bool
	}{
		{name: "create config", enabled: true, want: `{"hooks":{"preToolUse":[` + current + `]}}`},
		{name: "absent config without hooks"},
		{
			name: "replace managed entries and keep other keys and commands", enabled: true,
			file: `{"extra":"a && b","hooks":{"preToolUse":[` + current + `,"echo keep"],"stop":["wat hook --agent alpha --event stop","echo stop"]}}`,
			want: `{"extra":"a && b","hooks":{"preToolUse":["echo keep",` + current + `],"stop":["echo stop"]}}`,
		},
		{
			name: "remove entries when hooks are disabled",
			file: `{"hooks":{"preToolUse":[` + current + `]}}`,
			want: `{"hooks":{"preToolUse":[]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installer := testAgentInstaller()
			root := t.TempDir()
			path := filepath.Join(root, "alpha", "hooks.json")
			var written []byte
			call := Call{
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
	err := installer.install(Call{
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
	return agentInstaller{agent: testAgent, config: hooks.HookConfig{Path: "alpha/hooks.json", Reconcile: reconcileTestConfig}}
}

func reconcileTestConfig(file *hooks.JSONObject, managed func(string) bool, commands map[string]string) error {
	var byEvent map[string][]string
	if err := file.Get("hooks", &byEvent); err != nil {
		return err
	}
	if byEvent == nil {
		byEvent = map[string][]string{}
	}
	for event, kept := range byEvent {
		byEvent[event] = slices.DeleteFunc(kept, managed)
	}
	for event, command := range commands {
		byEvent[event] = append(byEvent[event], command)
	}
	return file.Set("hooks", byEvent)
}

const (
	testWat   = "/usr/bin/wat"
	testAgent = "alpha"
	testEvent = "preToolUse"
)

func parseTestCommand(command string) (hooks.HookCommand, bool) {
	program, flags, isHook := strings.Cut(command, " hook --agent ")
	agent, event, hasEvent := strings.Cut(flags, " --event ")
	return hooks.HookCommand{Program: strings.Trim(program, `"`), Agent: agent, Event: event}, isHook && hasEvent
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

func TestWatHookCommand_leavesABareNameUnquoted(t *testing.T) {
	if got := watHookCommand("wat", "claude", "Stop"); got != "wat hook --agent claude --event Stop" {
		t.Fatalf("watHookCommand = %q", got)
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
