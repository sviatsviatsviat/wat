package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatInstall_withoutModulesWritesNoEntries(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWat(t, binary, dir, "install")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, path := range []string{
		filepath.Join(".claude", "settings.json"),
		filepath.Join(".github", "hooks", "wat.json"),
		filepath.Join(".cursor", "hooks.json"),
	} {
		if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
			t.Fatalf("%s exists after install without modules (stat err = %v)", path, err)
		}
	}
}

func TestWatInstall_keepsForeignEntries(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)
	cursorDir := filepath.Join(dir, ".cursor")
	if err := os.MkdirAll(cursorDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"version":1,"hooks":{"stop":[{"type":"command","command":"echo keep-me"}]}}`
	if err := os.WriteFile(filepath.Join(cursorDir, "hooks.json"), []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runWat(t, binary, dir, "install", flagAgent, agentCursor)
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(cursorDir, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "echo keep-me") {
		t.Fatalf("hooks.json after install:\n%s", got)
	}
}

func TestWatInstall_removesTheHooksOfEarlierReleases(t *testing.T) {
	binary := buildWat(t)
	const foreign = "echo keep-me"
	tests := []struct{ agent, file, seed string }{
		{
			agent: agentClaude, file: filepath.Join(".claude", "settings.json"),
			seed: `{"hooks": {
  "PreToolUse": [{"hooks": [{"type": "command", "command": "wat hook --agent claude --event PreToolUse"}]}],
  "Stop": [{"hooks": [{"type": "command", "command": "echo keep-me"}, {"type": "command", "command": "wat hook --agent claude --event Stop"}]}]
}}`,
		},
		{
			agent: agentCopilot, file: filepath.Join(".github", "hooks", "wat.json"),
			seed: `{"version": 1, "hooks": {
  "PreToolUse": [{"type": "command", "command": "wat hook --agent copilot --event PreToolUse", "cwd": "."}],
  "Stop": [{"type": "command", "command": "echo keep-me"}, {"type": "command", "command": "wat hook --agent copilot --event Stop", "cwd": "."}]
}}`,
		},
		{
			agent: agentCursor, file: filepath.Join(".cursor", "hooks.json"),
			seed: `{"version": 1, "hooks": {
  "preToolUse": [{"type": "command", "command": "wat hook --agent cursor --event preToolUse"}],
  "stop": [{"type": "command", "command": "echo keep-me"}, {"type": "command", "command": "wat hook --agent cursor --event stop --fail-closed"}]
}}`,
		},
	}
	dir := t.TempDir()
	for _, tt := range tests {
		writeTree(t, dir, map[string]string{filepath.ToSlash(tt.file): tt.seed})
	}

	stdout, stderr, code := runWat(t, binary, dir, cmdInstall)

	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, tt := range tests {
		got, err := os.ReadFile(filepath.Join(dir, tt.file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(got), "wat hook") || !strings.Contains(string(got), foreign) {
			t.Errorf("%s after install, want no wat hook and %q:\n%s", tt.file, foreign, got)
		}
	}
}
