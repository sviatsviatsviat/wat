package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatInit_createsOnlyTheWatDirectory(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := runWat(t, binary, dir, "init")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "created .wat/\n" || stderr != "" {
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
	// wat has no built-in modules yet, so there is nothing to configure.
	if len(inner) != 0 {
		t.Fatalf(".wat/ holds %v, want it empty", inner)
	}

	stdout, _, code = runWat(t, binary, dir, "init")
	if code != 0 || stdout != "kept .wat/\n" {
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
		{name: "no event", args: []string{"hook", "--agent", "claude"}, want: "--agent and --event are required"},
		{name: "no agent", args: []string{"hook", "--event", "Stop"}, want: "--agent and --event are required"},
		{name: "unknown agent", args: []string{"hook", "--agent", "nosuch", "--event", "Stop"}, want: "unknown agent dialect"},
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
		"hook", "--agent", "claude", "--event", "Stop")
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
		{name: "open", agent: "claude", wantCode: 1},
		{name: "closed claude", agent: "claude", extra: []string{"--fail-closed"}, wantCode: 2},
		{name: "closed cursor", agent: "cursor", extra: []string{"--fail-closed"}, wantCode: 2},
		// Copilot treats exit 2 as a warning, so its fail-closed code is 1.
		{name: "closed copilot", agent: "copilot", extra: []string{"--fail-closed"}, wantCode: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"hook", "--agent", tt.agent, "--event", "Stop"}, tt.extra...)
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
