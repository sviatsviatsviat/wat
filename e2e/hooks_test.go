package e2e_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	agentClaude = "claude"
)

const (
	flagEvent      = "--event"
	flagFailClosed = "--fail-closed"
)

func TestWatInit_writesOneConfigFile(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := runWat(t, binary, dir, "init")
	if code != 0 || stdout != "created .wat.json\n" || stderr != "" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}

	top, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 1 || top[0].Name() != ".wat.json" || top[0].IsDir() {
		t.Fatalf("project holds %v, want only .wat.json", top)
	}
	written, err := os.ReadFile(filepath.Join(dir, ".wat.json"))
	if err != nil {
		t.Fatal(err)
	}
	var modules []string
	for _, line := range strings.Split(string(written), "\n") {
		if name, ok := strings.CutSuffix(strings.TrimPrefix(line, "  \""), "\": {"); ok && !strings.HasPrefix(line, "   ") {
			modules = append(modules, name)
		}
	}
	if !slices.Equal(modules, moduleNames) {
		t.Fatalf(".wat.json holds the modules %v, want %v\n%s", modules, moduleNames, written)
	}

	stdout, stderr, code = runWat(t, binary, dir, "init")
	if code != 0 || stdout != "updated .wat.json\n" || stderr != "" {
		t.Fatalf("re-run: exit = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}
	again, err := os.ReadFile(filepath.Join(dir, ".wat.json"))
	if err != nil || string(again) != string(written) {
		t.Fatalf("re-run changed .wat.json (err = %v):\n%s", err, again)
	}
}

func TestWatInit_leavesAnInvalidFileUntouched(t *testing.T) {
	binary := buildWat(t)
	const invalid = `{"files": {"size": {"maxkib": 7}}}`
	dir := hooktest.Project(t, invalid)

	stdout, stderr, code := runWat(t, binary, dir, "init")
	if code != 3 || stdout != "" || !strings.Contains(stderr, `unknown object member name "maxkib" within "/size"`) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 3 naming the key", code, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".wat.json"))
	if err != nil || string(got) != invalid {
		t.Fatalf(".wat.json = %q (err = %v), want it unchanged", got, err)
	}
}

func TestWatHook_requiresAgentAndEvent(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no event", args: []string{cmdHook, flagAgent, agentClaude}, want: "--agent and --event are required"},
		{name: "no agent", args: []string{cmdHook, flagEvent, stopEvent}, want: "--agent and --event are required"},
		{name: "unknown agent", args: []string{cmdHook, flagAgent, "nosuch", flagEvent, stopEvent}, want: "unknown agent dialect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(`{}`), tt.args...)
			if code != 1 {
				t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			if stdout != "" || !strings.Contains(stderr, tt.want) {
				t.Fatalf("stdout = %q, stderr = %q, want stderr containing %q", stdout, stderr, tt.want)
			}
		})
	}
}

func TestWatHook_withoutEnabledHooksWritesNoResponse(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWatWithStdin(t, binary, dir,
		strings.NewReader(`{"session_id":"s","hook_event_name":"Stop"}`),
		cmdHook, flagAgent, agentClaude, flagEvent, stopEvent)
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, `no handlers for "Stop"`) {
		t.Fatalf("stderr = %q, want the no-handlers warning", stderr)
	}
}

func TestWatHook_projectErrorsIgnoreFailClosed(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".wat.json"), []byte(`{"nosuch": {}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name  string
		agent string
		extra []string
	}{
		{name: "open", agent: agentClaude},
		{name: "closed claude", agent: agentClaude, extra: []string{flagFailClosed}},
		{name: "closed cursor", agent: "cursor", extra: []string{flagFailClosed}},
		{name: "closed copilot", agent: "copilot", extra: []string{flagFailClosed}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{cmdHook, flagAgent, tt.agent, flagEvent, stopEvent}, tt.extra...)
			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(`{}`), args...)
			if code != 3 {
				t.Fatalf("exit = %d, want 3\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			if stdout != "" || !strings.Contains(stderr, `no module named "nosuch"`) {
				t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
			}
		})
	}
}

func TestWatHook_failuresExitByAgent(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	for _, tt := range []struct {
		name, agent, event string
		extra              []string
		want               int
	}{
		{name: "open", agent: agentClaude, event: hookPreTool, want: 1},
		{name: "closed claude", agent: agentClaude, event: hookPreTool, extra: []string{flagFailClosed}, want: 2},
		{name: "closed cursor", agent: "cursor", event: "preToolUse", extra: []string{flagFailClosed}, want: 2},
		{name: "closed copilot", agent: "copilot", event: hookPreTool, extra: []string{flagFailClosed}, want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{cmdHook, flagAgent, tt.agent, flagEvent, tt.event}, tt.extra...)
			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(`not json`), args...)
			if code != tt.want || stdout != "" || !strings.Contains(stderr, "decode") {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d and a decode error", code, stdout, stderr, tt.want)
			}
		})
	}
}

func TestWatHook_withoutConfigFileRunsTheDefaultHooks(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := claudeHook(t, binary, dir, hookPreTool, map[string]any{
		toolNameKey: "Write",
		toolInputKey: map[string]any{
			filePathKey: filepath.Join(dir, ".wat.json"),
			contentKey:  `{"docs": {"enabled": false}}`,
		},
	})

	decision, reason := permissionOf(t, stdout, stderr, code)

	if decision != "ask" || !strings.Contains(reason, "Exemption guard") {
		t.Fatalf("decision = %q, reason = %q, want the default exemption guard to ask", decision, reason)
	}
}
