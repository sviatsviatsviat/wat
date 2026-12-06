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

// newRepo creates an empty repository with a main branch in a temporary
// directory that git does not search above, and returns its root.
func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	runGit(t, root, "init", "--quiet", "-b", mainBranch)
	return root
}

// runGit runs git in dir with a local identity.
func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)
	cmd := exec.CommandContext(context.Background(), "git", full...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
}

// newBranch creates the feature branch at HEAD and switches to it.
func newBranch(t *testing.T, root string) {
	t.Helper()
	runGit(t, root, "switch", "--quiet", "-c", featureBranch)
}

// switchTo switches to the existing branch.
func switchTo(t *testing.T, root, name string) {
	t.Helper()
	runGit(t, root, "switch", "--quiet", name)
}

// writeFile writes content to the slash-separated path under root, creating
// its directories.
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

// commitFiles writes the files (path to content), removes the paths in
// remove, and commits everything.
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
