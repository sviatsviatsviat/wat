package branch

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	mainBranch    = "main"
	featureBranch = "feature"
	keepFile      = "keep.txt"
	editFile      = "edit.txt"
	keepText      = "keep\n"
	oneText       = "one\n"
	xText         = "x\n"
	bText         = "b\n"
	mText         = "m\n"
)

func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	runGit(t, root, "init", "--quiet", "-b", mainBranch)
	return root
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)
	cmd := exec.CommandContext(context.Background(), "git", full...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
}

func newBranch(t *testing.T, root string) {
	t.Helper()
	runGit(t, root, "switch", "--quiet", "-c", featureBranch)
}

func switchTo(t *testing.T, root, name string) {
	t.Helper()
	runGit(t, root, "switch", "--quiet", name)
}

func writeFile(t *testing.T, root, path, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func commitFiles(t *testing.T, root string, files map[string]string, remove ...string) {
	t.Helper()
	for path, content := range files {
		writeFile(t, root, path, content)
	}
	for _, path := range remove {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, root, "add", "--all")
	runGit(t, root, "commit", "--quiet", "-m", "commit")
}
