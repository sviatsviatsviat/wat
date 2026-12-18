package e2e_test

import (
	"encoding/json"
	"os"
	"os/exec"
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

func TestWatInstall_copilotEntriesRunInTheRepository(t *testing.T) {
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
	if !strings.Contains(string(got), `"cwd": "."`) {
		t.Fatalf("wat.json after install:\n%s", got)
	}
}

func TestWatInstall_namesTheRunningWatWhenItIsNotOnPath(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()
	cmd := exec.Command(binary, "install", flagAgent, "copilot")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wat install: %v\n%s", err, out)
	}

	data, err := os.ReadFile(filepath.Join(dir, ".github", "hooks", "wat.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Hooks map[string][]struct {
			Command string `json:"command"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	entries := config.Hooks["Stop"]
	if len(entries) != 1 {
		t.Fatalf("Stop entries = %d, want 1\n%s", len(entries), data)
	}
	quoted, _, ok := strings.Cut(entries[0].Command, " hook ")
	if !ok {
		t.Fatalf("command %q does not run wat hook", entries[0].Command)
	}
	program := strings.ReplaceAll(strings.Trim(quoted, `"`), `\\`, `\`)
	if got, want := realPath(t, program), realPath(t, binary); got != want {
		t.Fatalf("command names %q, want %q", got, want)
	}
}

func realPath(t *testing.T, path string) string {
	t.Helper()
	// os.Executable may report symbolic links, and on Windows short names,
	// differently from the path the test ran.
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}
