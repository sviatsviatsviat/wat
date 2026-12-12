package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("// Package a is two.\npackage a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git := func(cmd *exec.Cmd) ([]byte, error) {
		switch cmd.Args[1] {
		case "merge-base":
			return []byte("abc\n"), nil
		case "diff":
			return []byte("M\x00a.go\x00M\x00x/testdata/b.go\x00"), nil
		}
		asked, err := io.ReadAll(cmd.Stdin)
		if err != nil || string(asked) != "abc:./a.go\n" {
			return nil, fmt.Errorf("unexpected object %q: %w", asked, err)
		}
		return []byte("1 blob 2\n// Package a is one.\npackage a\n\n"), nil
	}
	noBase := func(*exec.Cmd) ([]byte, error) { return nil, errors.New("exit status 128") }
	cases := []struct {
		name           string
		args           []string
		annotate       bool
		git            outputFunc
		code           int
		stdout, stderr string
	}{
		{name: "warning", git: git, args: []string{dir}, stdout: "warning: a.go:1: only comments changed;"},
		{name: "annotation", git: git, args: []string{dir}, annotate: true, stdout: "::warning file=a.go,line=1::only comments changed;"},
		{name: "no merge base", git: noBase, args: []string{dir}, code: 2, stderr: "git merge-base origin/main HEAD: exit status 128"},
		{name: "two directories", git: git, args: []string{dir, dir}, code: 2, stderr: "usage:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := run(tc.args, tc.annotate, tc.git, &stdout, &stderr); code != tc.code {
				t.Errorf("run() = %d, want %d", code, tc.code)
			}
			if !strings.HasPrefix(stdout.String(), tc.stdout) || tc.stdout == "" && stdout.Len() > 0 {
				t.Errorf("stdout = %q, want %q", stdout.String(), tc.stdout)
			}
			if !strings.Contains(stderr.String(), tc.stderr) || tc.stderr == "" && stderr.Len() > 0 {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.stderr)
			}
		})
	}
}
