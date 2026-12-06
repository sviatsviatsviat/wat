package e2e_test

import (
	"os"
	"os/exec"
	"path/filepath"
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

// gitRepo runs git with args in dir and fails the test if git fails.
func gitRepo(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestWatCheck_docsAndFilesModules(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		"docs.toml":  "[checks.links]\nenabled = true\n",
		"files.toml": "[checks.size]\nenabled = true\n",
	})
	files := map[string]string{
		"README.md":        "See [the guide](docs/guide.md) and [the plan](docs/plan.md).\n",
		"docs/guide.md":    "Back to [the readme](../README.md).\n",
		"fixture.bin":      strings.Repeat("x", 512*1024+1),
		"ignored/notes.md": "[gone](gone.md)\n",
		".gitignore":       "ignored/\n",
		"untracked-new.md": "[gone](gone.md)\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gitRepo(t, dir, "init", "--quiet")
	gitRepo(t, dir, "add", "README.md", "docs", "fixture.bin", ".gitignore")

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	want := "docs/links: README.md:1: broken link docs/plan.md\n" +
		"docs/links: untracked-new.md:1: broken link gone.md\n" +
		"files/size: fixture.bin: 513 KiB is over the 512 KiB limit\n"
	if stdout != want || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want stdout %q", stdout, stderr, want)
	}
}
