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
