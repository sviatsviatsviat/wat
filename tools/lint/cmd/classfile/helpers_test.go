package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	aGo        = "a.go"
	bGo        = "b.go"
	fooGo      = "foo.go"
	fakeTestGo = "fake_test.go"

	// fooClass is a package p with the class Foo, correctly placed in foo.go.
	fooClass = "package p\n\ntype Foo struct{}\n\nfunc (Foo) Bar() {}\n"
)

// writeTree writes files, relative to dir, and fails the test on an error.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// readTree returns the files of dir by name.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		got[e.Name()] = string(b)
	}
	return got
}

func sameTree(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// checkCompiles type-checks each package of dir, so a fix that drops a needed
// import or loses a declaration fails the test. Only the standard library may
// be imported.
func checkCompiles(t *testing.T, dir string) {
	t.Helper()
	fset := token.NewFileSet()
	pkgs := map[string][]*ast.File{}
	for name := range readTree(t, dir) {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("fixed file does not parse: %v", err)
		}
		pkgs[f.Name.Name] = append(pkgs[f.Name.Name], f)
	}
	for name, files := range pkgs {
		conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
		if _, err := conf.Check(name, fset, files, nil); err != nil {
			t.Errorf("package %s does not type-check: %v", name, err)
		}
	}
}
