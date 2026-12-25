package e2e_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	agentClaude  = "claude"
	agentCopilot = "copilot"
	agentCursor  = "cursor"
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
	dir := writeProject(t, invalid)

	stdout, stderr, code := runWat(t, binary, dir, "init")
	if code != 1 || stdout != "" || !strings.Contains(stderr, `unknown object member name "maxkib" within "/size"`) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 1 naming the key", code, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".wat.json"))
	if err != nil || string(got) != invalid {
		t.Fatalf(".wat.json = %q (err = %v), want it unchanged", got, err)
	}
}
