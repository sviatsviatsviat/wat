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

func TestWatInstall_removesOldWatRunEntries(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)
	cursorDir := filepath.Join(dir, ".cursor")
	if err := os.MkdirAll(cursorDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"version":1,"hooks":{"stop":[` +
		`{"type":"command","command":"wat run --agent cursor --event stop"},` +
		`{"type":"command","command":"echo keep-me"}]}}`
	if err := os.WriteFile(filepath.Join(cursorDir, "hooks.json"), []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runWat(t, binary, dir, "install", "--agent", "cursor")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(cursorDir, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "wat run") || !strings.Contains(string(got), "echo keep-me") {
		t.Fatalf("hooks.json after install:\n%s", got)
	}
}
