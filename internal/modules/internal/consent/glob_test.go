package consent

import (
	"fmt"
	"testing"
)

// Patterns and names that several test tables share.
const (
	lockFile     = "pnpm-lock.yaml"
	subLockFile  = "sub/" + lockFile
	testdataGlob = "testdata/**"
	lockGlob     = "*.lock"
	docPath      = "docs/a.md"
	anyDepthDoc  = "**/a.md"
	midGlob      = "a/**/b.txt"
)

func TestGlob(t *testing.T) {
	tests := []struct {
		pattern, name string
		valid, match  bool
	}{
		{pattern: lockFile, name: lockFile, valid: true, match: true},
		{pattern: lockFile, name: "a/b/pnpm-lock.yaml", valid: true, match: true},
		{pattern: lockFile, name: "a/pnpm-lock.yaml.bak", valid: true},
		{pattern: lockGlob, name: "x/y/Cargo.lock", valid: true, match: true},
		{pattern: lockGlob, name: "lock.d/file", valid: true},
		{pattern: "go.sum", name: "vendor/go.sum/x", valid: true},
		{pattern: docPath, name: docPath, valid: true, match: true},
		{pattern: docPath, name: "x/docs/a.md", valid: true},
		{pattern: "docs/*.md", name: docPath, valid: true, match: true},
		{pattern: "docs/*.md", name: "docs/sub/a.md", valid: true},
		{pattern: anyDepthDoc, name: "a.md", valid: true, match: true},
		{pattern: anyDepthDoc, name: "x/y/a.md", valid: true, match: true},
		{pattern: anyDepthDoc, name: "x/b.md", valid: true},
		{pattern: testdataGlob, name: "testdata/a", valid: true, match: true},
		{pattern: testdataGlob, name: "testdata/a/b/c", valid: true, match: true},
		{pattern: testdataGlob, name: "testdata", valid: true, match: true},
		{pattern: testdataGlob, name: "x/testdata/a", valid: true},
		{pattern: midGlob, name: "a/b.txt", valid: true, match: true},
		{pattern: midGlob, name: "a/x/y/b.txt", valid: true, match: true},
		{pattern: midGlob, name: "a/x/c.txt", valid: true},
		{pattern: "a/**/b/**/c", name: "a/b/c", valid: true, match: true},
		{pattern: "a/**/b/**/c", name: "a/1/b/2/3/c", valid: true, match: true},
		{pattern: "a/[b", name: "a/b", valid: false},
		{pattern: "[", name: "x", valid: false},
		{pattern: "a/**/[", name: "a/b", valid: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s", tt.pattern, tt.name), func(t *testing.T) {
			if got := GlobValid(tt.pattern); got != tt.valid {
				t.Errorf("GlobValid(%q) = %v, want %v", tt.pattern, got, tt.valid)
			}
			if got := GlobMatch(tt.pattern, tt.name); got != tt.match {
				t.Errorf("GlobMatch(%q, %q) = %v, want %v", tt.pattern, tt.name, got, tt.match)
			}
		})
	}
}
