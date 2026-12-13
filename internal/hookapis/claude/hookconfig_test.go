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

func TestHookConfig_Commands(t *testing.T) {
	file := parseConfig(t, `{"hooks":{"Stop":[{"hooks":[{"command":"cd \"$CLAUDE_PROJECT_DIR\" && wat a"},{"type":"prompt","command":"no"},{"type":"command","command":"cd /tmp && wat b"}]}]}}`)
	got, err := hookConfig().Commands(file)
	want := []common.InstalledCommand{{Event: stopEvent, Command: "wat a"}, {Event: stopEvent, Command: "cd /tmp && wat b"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Commands = %v, %v, want %v", got, err, want)
	}
}

func TestHookConfig_malformed(t *testing.T) {
	for _, content := range []string{`{"hooks":[]}`, `{"hooks":{"Stop":[{"hooks":[1]}]}}`} {
		if _, err := hookConfig().Commands(parseConfig(t, content)); err == nil {
			t.Errorf("Commands(%s) succeeded", content)
		}
	}
}

func TestDisabledHooks(t *testing.T) {
	for content, want := range map[string]int{`{}`: 0, `{"disableAllHooks":false}`: 0, `{"disableAllHooks":true}`: 1} {
		if got := disabledHooks(parseConfig(t, content)); len(got) != want {
			t.Errorf("disabledHooks(%s) = %v, want %d", content, got, want)
		}
	}
}
