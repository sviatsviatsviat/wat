package e2e_test

import (
	"fmt"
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

	stdout, stderr, code := runWat(t, binary, dir, "install", flagAgent, "cursor")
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

func TestWatInstall_copilotEntriesRunBareWatInTheRepository(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := runWat(t, binary, dir, "install", flagAgent, "copilot")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".github", "hooks", "wat.json"))
	if err != nil {
		t.Fatal(err)
	}
	// runWat puts the built wat first on PATH, so the entries name it bare.
	for _, want := range []string{`"cwd": "."`, `"command": "wat hook --agent copilot --event Stop"`} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("wat.json after install misses %s:\n%s", want, got)
		}
	}
}

func TestWatInstall_writesThePostToolEntry(t *testing.T) {
	binary := buildWat(t)
	tests := []struct{ agent, file, event string }{
		{agent: agentClaude, file: filepath.Join(".claude", "settings.json"), event: "PostToolUse"},
		{agent: agentCopilot, file: filepath.Join(".github", "hooks", "wat.json"), event: "PostToolUse"},
		{agent: agentCursor, file: filepath.Join(".cursor", "hooks.json"), event: "postToolUse"},
	}
	for _, tt := range tests {
		t.Run(tt.agent, func(t *testing.T) {
			dir := t.TempDir()

			stdout, stderr, code := runWat(t, binary, dir, "install", flagAgent, tt.agent)
			if code != 0 {
				t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			got, err := os.ReadFile(filepath.Join(dir, tt.file))
			if err != nil {
				t.Fatal(err)
			}
			if want := fmt.Sprintf("wat hook --agent %s --event %s", tt.agent, tt.event); !strings.Contains(string(got), want) {
				t.Fatalf("%s after install misses %q:\n%s", tt.file, want, got)
			}
		})
	}
}
