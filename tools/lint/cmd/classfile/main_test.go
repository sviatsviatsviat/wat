package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type runCase struct {
	name       string
	files      map[string]string
	args       func(dir string) []string
	wantCode   int
	wantStdout string
	wantStderr string
}

var runCases = []runCase{
	{
		name:     "a clean tree exits 0 and prints nothing",
		files:    map[string]string{fooGo: fooClass},
		args:     func(dir string) []string { return []string{dir} },
		wantCode: 0,
	},
	{
		name:       "findings are printed and exit 1 without -fix, and the tree is untouched",
		files:      map[string]string{aGo: fooClass},
		args:       func(dir string) []string { return []string{dir + "/..."} },
		wantCode:   1,
		wantStdout: "a.go:3:6: class Foo belongs in foo.go, not a.go\n",
	},
	{
		name:       "a file that does not parse exits 2",
		files:      map[string]string{aGo: "package p\n\nfunc (\n"},
		args:       func(dir string) []string { return []string{dir} },
		wantCode:   2,
		wantStderr: "does not parse",
	},
	{
		name:       "an unknown flag exits 2",
		args:       func(string) []string { return []string{"-nope"} },
		wantCode:   2,
		wantStderr: "usage: classfile",
	},
	{
		name:       "-h prints usage and exits 0",
		args:       func(string) []string { return []string{"-h"} },
		wantCode:   0,
		wantStderr: "usage: classfile",
	},
	{
		name:       "a missing directory exits 2",
		args:       func(dir string) []string { return []string{filepath.Join(dir, "missing")} },
		wantCode:   2,
		wantStderr: "classfile:",
	},
}

func TestRun(t *testing.T) {
	for _, tt := range runCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, tt.files)
			var stdout, stderr bytes.Buffer
			code := run(tt.args(dir), &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := strings.ReplaceAll(stdout.String(), dir+string(filepath.Separator), ""); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) || (tt.wantStderr == "") != (stderr.Len() == 0) {
				t.Errorf("stderr = %q, want it to hold %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantStdout != "" && !sameTree(tt.files, readTree(t, dir)) {
				t.Errorf("a run without -fix changed the tree: %v", readTree(t, dir))
			}
		})
	}
}

func TestPackageDirs(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a", "a/b", "testdata", ".hidden", "_x", "vendor", "node_modules", "empty"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
		if d != "empty" {
			writeTree(t, filepath.Join(root, d), map[string]string{"x.go": "package x\n"})
		}
	}
	dirs, err := packageDirs([]string{root, filepath.Join(root, "a") + "/..."})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range dirs {
		rel, _ := filepath.Rel(root, d)
		got = append(got, filepath.ToSlash(rel))
	}
	if want := "a, a/b"; strings.Join(got, ", ") != want {
		t.Errorf("packageDirs = %v, want %s", got, want)
	}
}
