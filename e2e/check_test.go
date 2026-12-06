package e2e_test

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func moduleProject(t *testing.T, files map[string]string) string {
	t.Helper()
	return hooktest.Project(t, files)
}

func TestWatCheck_emptyProject(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want both empty", stdout, stderr)
	}
}

func TestWatCheck_unknownModuleConfig(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{"nosuchmodule.toml": "[checks.x]\nenabled = true\n"})

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 3 {
		t.Fatalf("exit = %d, want 3\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, `no module named "nosuchmodule"`) {
		t.Fatalf("stderr = %q, want the unknown module", stderr)
	}
}

func TestWatCheck_unknownArgument(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWat(t, binary, dir, "check", "nosuchmodule")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" || !strings.Contains(stderr, `unknown module "nosuchmodule"`) {
		t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
	}
}

func TestWatCheck_withoutProject(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 3 {
		t.Fatalf("exit = %d, want 3\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "wat check:") {
		t.Fatalf("stderr = %q", stderr)
	}
}
