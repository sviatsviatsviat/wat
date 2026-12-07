// Package moduletest writes the small modules that the tests of the checks run
// on, and judges what a command printed about them.
package moduletest

import (
	"io"
	"maps"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// Write writes files, by slash-separated path, as a module named m in a new
// temporary directory, which it returns. It leaves files as they are and fails
// the test on an error.
func Write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := maps.Clone(files)
	all["go.mod"] = "module m\n\ngo 1.27\n"
	fsys := fstest.MapFS{}
	for name, content := range all {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	if err := os.CopyFS(dir, fsys); err != nil {
		t.Fatal(err)
	}
	return dir
}

// CheckRun runs a command with args and fails the test unless it returns code
// and each of stdout and stderr contains its string, or is empty when that
// string is.
func CheckRun(t *testing.T, run func(args []string, stdout, stderr io.Writer) int, args []string, code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	got := run(args, &out, &errOut)
	if got != code || !holds(out.String(), stdout) || !holds(errOut.String(), stderr) {
		t.Errorf("run = %d, stdout %q, stderr %q", got, &out, &errOut)
	}
}

// holds reports whether got contains want, or is empty when want is.
func holds(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.Contains(got, want)
}
