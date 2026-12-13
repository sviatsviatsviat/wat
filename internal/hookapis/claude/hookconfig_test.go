package claude

import (
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	stopEvent   = "Stop"
	managedLine = "wat hook --agent claude --event Stop"
)

func isManaged(command string) bool { return strings.HasPrefix(command, "wat ") }

func parseConfig(t *testing.T, content string) common.JSONObject {
	t.Helper()
	var file common.JSONObject
	if err := file.UnmarshalJSON([]byte(content)); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestHookConfig_Reconcile(t *testing.T) {
	const added = `{"type":"command","command":"cd \"$CLAUDE_PROJECT_DIR\" && wat hook --agent claude --event Stop"}`
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "empty file", file: `{}`, want: `{"hooks":{"Stop":[{"hooks":[` + added + `]}]}}`},
		{
			name: "keeps other keys and handlers and replaces wat",
			file: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"command","command":"wat old"},{"type":"prompt","command":"wat prompt"}]}]}}`,
			want: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"prompt","command":"wat prompt"},` + added + `]}]}}`,
		},
		{
			name: "drops a group and an event that held only wat",
			file: `{"hooks":{"PreToolUse":[{"hooks":[{"command":"cd \"$CLAUDE_PROJECT_DIR\" && wat old"}]}],"Stop":[{"if":"x","hooks":[{"command":"wat old"}]}]}}`,
			want: `{"hooks":{"Stop":[{"hooks":[` + added + `]}]}}`,
		},
		{
			name: "adds to the first default group only",
			file: `{"hooks":{"Stop":[{"hooks":[{"command":"a"}]},{"hooks":[{"command":"b"}]}]}}`,
			want: `{"hooks":{"Stop":[{"hooks":[{"command":"a"},` + added + `]},{"hooks":[{"command":"b"}]}]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := parseConfig(t, tt.file)
			if err := (hookConfig{}).Reconcile(&file, isManaged, map[string]string{stopEvent: managedLine}); err != nil {
				t.Fatal(err)
			}
			got, err := file.MarshalJSON()
			if err != nil || string(got) != tt.want {
				t.Fatalf("Reconcile = %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestHookConfig_Commands(t *testing.T) {
	file := parseConfig(t, `{"hooks":{"Stop":[{"hooks":[{"command":"cd \"$CLAUDE_PROJECT_DIR\" && wat a"},{"type":"prompt","command":"no"},{"type":"command","command":"cd /tmp && wat b"}]}]}}`)
	got, err := hookConfig{}.Commands(file)
	want := []common.InstalledCommand{{Event: stopEvent, Command: "wat a"}, {Event: stopEvent, Command: "cd /tmp && wat b"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Commands = %v, %v, want %v", got, err, want)
	}
}

func TestHookConfig_malformed(t *testing.T) {
	for _, content := range []string{`{"hooks":[]}`, `{"hooks":{"Stop":[{"hooks":[1]}]}}`} {
		if _, err := (hookConfig{}).Commands(parseConfig(t, content)); err == nil {
			t.Errorf("Commands(%s) succeeded", content)
		}
	}
	file := parseConfig(t, `{"hooks":[]}`)
	if err := (hookConfig{}).Reconcile(&file, isManaged, nil); err == nil {
		t.Error("Reconcile succeeded")
	}
}

func TestDisabledHooks(t *testing.T) {
	for content, want := range map[string]int{`{}`: 0, `{"disableAllHooks":false}`: 0, `{"disableAllHooks":true}`: 1} {
		if got := disabledHooks(parseConfig(t, content)); len(got) != want {
			t.Errorf("disabledHooks(%s) = %v, want %d", content, got, want)
		}
	}
}
