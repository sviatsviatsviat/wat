package e2e_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	agentClaude = "claude"
)

const (
	flagEvent      = "--event"
	flagFailClosed = "--fail-closed"
)

func TestWatInit_createsOnlyTheWatDirectory(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := runWat(t, binary, dir, "init")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "created .wat/\ncreated .wat/agent-context.toml\ncreated .wat/docs.toml\ncreated .wat/files.toml\ncreated .wat/decisions.toml\ncreated .wat/changelog.toml\ncreated .wat/ci-pins.toml\ncreated .wat/exemptions.toml\ncreated .wat/dependencies.toml\n" || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
	}

	top, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 1 || top[0].Name() != ".wat" || !top[0].IsDir() {
		t.Fatalf("project holds %v, want only .wat/", top)
	}
	inner, err := os.ReadDir(filepath.Join(dir, ".wat"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range inner {
		names = append(names, entry.Name())
	}
	if want := []string{"agent-context.toml", changelogTOML, "ci-pins.toml", "decisions.toml", "dependencies.toml", "docs.toml", "exemptions.toml", filesTOML}; !slices.Equal(names, want) {
		t.Fatalf(".wat/ holds %v, want %v", names, want)
	}

	stdout, _, code = runWat(t, binary, dir, "init")
	if code != 0 || stdout != "kept .wat/\nkept .wat/agent-context.toml\nkept .wat/docs.toml\nkept .wat/files.toml\nkept .wat/decisions.toml\nkept .wat/changelog.toml\nkept .wat/ci-pins.toml\nkept .wat/exemptions.toml\nkept .wat/dependencies.toml\n" {
		t.Fatalf("re-run: exit = %d, stdout = %q", code, stdout)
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

func TestWatHook_projectErrorsFailClosed(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir() // no .wat/

	for _, tt := range []struct {
		name     string
		agent    string
		extra    []string
		wantCode int
	}{
		{name: "open", agent: agentClaude, wantCode: 1},
		{name: "closed claude", agent: agentClaude, extra: []string{flagFailClosed}, wantCode: 2},
		{name: "closed cursor", agent: "cursor", extra: []string{flagFailClosed}, wantCode: 2},
		// Copilot treats exit 2 as a warning, so its fail-closed code is 1.
		{name: "closed copilot", agent: "copilot", extra: []string{flagFailClosed}, wantCode: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{cmdHook, flagAgent, tt.agent, flagEvent, stopEvent}, tt.extra...)
			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(`{}`), args...)
			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, stdout, stderr)
			}
			if stdout != "" || !strings.Contains(stderr, "does not contain a .wat/ directory") {
				t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
			}
		})
	}
}
