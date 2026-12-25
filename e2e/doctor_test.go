package e2e_test

import (
	"strings"
	"testing"
)

func TestWatDoctor_freshInit(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()
	if _, _, code := runWat(t, binary, dir, "init"); code != 0 {
		t.Fatalf("wat init exit = %d", code)
	}

	stdout, stderr, code := runWat(t, binary, dir, "doctor")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "FAIL") {
		t.Fatalf("stdout:\n%s", stdout)
	}
}

func TestWatDoctor_passesAfterInstall(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{".cursor/hooks.json": `{"version": 1, "hooks": {"stop": [{"command": "wat hook --agent cursor --event stop"}]}}`})
	if stdout, _, code := runWat(t, binary, dir, "doctor"); code != 4 || !strings.Contains(stdout, `unregistered --event "stop" is still installed`) {
		t.Fatalf("wat doctor before the install: exit = %d, stdout = %q, want 4 and the entry of an earlier release", code, stdout)
	}
	if _, stderr, code := runWat(t, binary, dir, "install", "--wat-path", binary); code != 0 {
		t.Fatalf("wat install exit = %d, stderr = %q", code, stderr)
	}

	stdout, stderr, code := runWat(t, binary, dir, "doctor")

	if code != 0 || stderr != "" || strings.Contains(stdout, "FAIL") || strings.Contains(stdout, "WARN") {
		t.Fatalf("wat doctor exit = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}
}

func TestWatDoctor_invalidConfig(t *testing.T) {
	binary := buildWat(t)
	dir := writeProject(t, `{"files": {"size": {"maxkib": 7}}}`)

	stdout, stderr, code := runWat(t, binary, dir, "doctor")
	if code != 4 {
		t.Fatalf("exit = %d, want 4\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{"FAIL", `unknown object member name "maxkib" within "/size"`, "fix the problems named above in .wat.json"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout missing %q:\n%s", want, stdout)
		}
	}
}
