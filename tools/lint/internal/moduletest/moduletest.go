// Package moduletest writes the small modules that the tests of the checks run
// on.
package moduletest

import (
	"maps"
	"os"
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
