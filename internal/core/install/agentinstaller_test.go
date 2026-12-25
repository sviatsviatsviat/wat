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
	}{
		{name: "absent config is not created"},
		{
			name: "remove managed entries and keep other keys and commands",
			file: `{"extra":"a && b","hooks":{"preToolUse":[` + current + `,"echo keep"],"stop":["wat hook --agent alpha --event stop","echo stop"]}}`,
			want: `{"extra":"a && b","hooks":{"preToolUse":["echo keep"],"stop":["echo stop"]}}`,
		},
		{
			name: "keep the entries of another agent",
			file: `{"hooks":{"preToolUse":["wat hook --agent beta --event preToolUse"]}}`,
			want: `{"hooks":{"preToolUse":["wat hook --agent beta --event preToolUse"]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installer := testAgentInstaller()
			root := t.TempDir()
			path := filepath.Join(root, "alpha", "hooks.json")
			var written []byte
			call := Call{
				Root: root, WatPath: testWat, ParseHookCommand: parseTestCommand,
				Stat: func(string) (os.FileInfo, error) { return nil, configError(tt.file) },
				ReadFile: func(pathRead string) ([]byte, error) {
					if pathRead != path {
						t.Fatalf("read %q, want %q", pathRead, path)
					}
					return []byte(tt.file), configError(tt.file)
				},
				WriteFile: func(pathWritten string, data []byte, _ os.FileMode) error {
					if pathWritten != path {
						t.Fatalf("wrote %q, want %q", pathWritten, path)
					}
					written = data
					return nil
				},
			}
			if err := installer.install(call); err != nil {
				t.Fatal(err)
			}
			if tt.want == "" {
				if written != nil {
					t.Fatalf("wrote %q for an absent config", written)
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
		Root: root, WatPath: testWat, ParseHookCommand: parseTestCommand,
		Stat:     func(string) (os.FileInfo, error) { return nil, nil },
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

func testAgentInstaller() agentInstaller {
	return agentInstaller{agent: testAgent, config: hooks.HookConfig{Path: "alpha/hooks.json", Reconcile: reconcileTestConfig}}
}

func reconcileTestConfig(file *hooks.JSONObject, managed func(string) bool, _ map[string]string) error {
	var byEvent map[string][]string
	if err := file.Get("hooks", &byEvent); err != nil {
		return err
	}
	for event, kept := range byEvent {
		byEvent[event] = slices.DeleteFunc(kept, managed)
	}
	return file.Set("hooks", byEvent)
}

const (
	testWat   = "/usr/bin/wat"
	testAgent = "alpha"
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
