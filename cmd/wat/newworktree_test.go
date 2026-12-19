package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewWorkTree(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	outer := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", outer)
	repo := filepath.Join(outer, "repo")
	linked := filepath.Join(outer, "linked")
	if err := os.MkdirAll(filepath.Join(repo, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(context.Background(), "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	git("init", "--quiet", "-b", "main")
	git("commit", "--quiet", "--allow-empty", "-m", "init")
	git("worktree", "add", "--quiet", "-b", "other", linked)
	nested := filepath.Join(repo, "nested")
	if err := os.Mkdir(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	other := exec.CommandContext(context.Background(), "git", "init", "--quiet", nested)
	if out, err := other.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	alias := filepath.Join(outer, "alias")
	if err := os.Symlink(repo, alias); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(outer, "plain")
	if err := os.Mkdir(plain, 0o700); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		root string
		dir  string
		want string
	}{
		{name: "the top of a work tree", root: repo, dir: repo, want: repo},
		{name: "a subdirectory", root: repo, dir: filepath.Join(repo, "sub"), want: repo},
		{name: "a path through a symlink", root: repo, dir: filepath.Join(alias, "sub"), want: alias},
		{name: "a linked worktree", root: repo, dir: linked, want: linked},
		{name: "the main checkout from a linked worktree", root: linked, dir: filepath.Join(repo, "sub"), want: repo},
		{name: "another repository inside the work tree", root: repo, dir: nested, want: ""},
		{name: "a launch directory in no work tree", root: plain, dir: repo, want: ""},
		{name: "a directory in no work tree", root: repo, dir: plain, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newWorkTree(tt.root)(context.Background(), tt.dir)
			if err != nil || got != tt.want {
				t.Fatalf("lookup of %q from %q = %q, %v, want %q", tt.dir, tt.root, got, err, tt.want)
			}
		})
	}
}

func TestNewWorkTree_directoryOfAFileToCreateOrInsideGit(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repo := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(repo))
	if out, err := exec.CommandContext(context.Background(), "git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "a directory that does not exist yet", dir: filepath.Join(repo, "new", "deeper"), want: repo},
		{name: "a directory inside .git", dir: filepath.Join(repo, ".git", "hooks"), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newWorkTree(repo)(context.Background(), tt.dir)
			if err != nil || got != tt.want {
				t.Fatalf("lookup of %q = %q, %v, want %q", tt.dir, got, err, tt.want)
			}
		})
	}
}
