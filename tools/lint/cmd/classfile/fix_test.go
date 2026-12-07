package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

type fixCase struct {
	name  string
	files map[string]string
	// want holds the files that must come out as given; a file of the input
	// that is not listed is deleted.
	want map[string]string
	// notes is the text stderr must hold, "" when it must be empty.
	notes string
	// left is what stdout lists as still wrong, "" when the tree is clean.
	left string
}

var fixCases = []fixCase{
	{
		name: "moves a class with its methods to a new file and prunes imports",
		files: map[string]string{
			aGo: "package p\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\n// Foo is a class.\ntype Foo struct{}\n\n// Bar prints.\nfunc (Foo) Bar() { fmt.Println(\"x\") }\n\nfunc keep() string { return strings.ToUpper(\"k\") }\n",
			bGo: "package p\n\nfunc (f *Foo) Baz() {}\n",
		},
		want: map[string]string{
			aGo:   "package p\n\nimport (\n\t\"strings\"\n)\n\nfunc keep() string { return strings.ToUpper(\"k\") }\n",
			fooGo: "package p\n\nimport \"fmt\"\n\n// Foo is a class.\ntype Foo struct{}\n\n// Bar prints.\nfunc (Foo) Bar() { fmt.Println(\"x\") }\n\nfunc (f *Foo) Baz() {}\n",
		},
	},
	{
		name: "appends to an existing file and merges its imports",
		files: map[string]string{
			aGo:   "package p\n\nimport \"strings\"\n\ntype Foo struct{}\n\nfunc (Foo) Up(s string) string { return strings.ToUpper(s) }\n",
			fooGo: "package p\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n",
		},
		want: map[string]string{
			fooGo: "package p\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nvar _ = fmt.Sprint\n\ntype Foo struct{}\n\nfunc (Foo) Up(s string) string { return strings.ToUpper(s) }\n",
		},
	},
	{
		name: "splits a type group and keeps the doc and trailing comments",
		files: map[string]string{
			aGo: "package p\n\ntype (\n\t// Foo is a class.\n\tFoo struct{} // trailing\n\n\tkind int\n)\n\nfunc (Foo) Bar() {}\n",
		},
		want: map[string]string{
			aGo:   "package p\n\ntype (\n\tkind int\n)\n",
			fooGo: "package p\n\n// Foo is a class.\ntype Foo struct{} // trailing\n\nfunc (Foo) Bar() {}\n",
		},
	},
	{
		name: "evicts a foreign type from a class file",
		files: map[string]string{
			fooGo: "package p\n\ntype Foo struct{}\n\nfunc (Foo) Bar() {}\n\n// Iface is a contract.\ntype Iface interface{ Bar() }\n",
		},
		want: map[string]string{
			fooGo:      fooClass,
			"iface.go": "package p\n\n// Iface is a contract.\ntype Iface interface{ Bar() }\n",
		},
	},
	{
		name: "deletes a file that is left empty and keeps one with a package doc",
		files: map[string]string{
			aGo: fooClass,
			bGo: "// Package p is documented here.\npackage p\n\ntype Baz struct{}\n\nfunc (Baz) Bar() {}\n",
		},
		want: map[string]string{
			bGo:      "// Package p is documented here.\npackage p\n",
			fooGo:    fooClass,
			"baz.go": "package p\n\ntype Baz struct{}\n\nfunc (Baz) Bar() {}\n",
		},
	},
	{
		name: "moves a class of a test file to a test file and leaves a test-only method",
		files: map[string]string{
			fooGo:            fooClass,
			"export_test.go": "package p\n\nfunc (Foo) Hook() {}\n",
			"fakes_test.go":  "package p\n\ntype fake struct{}\n\nfunc (fake) Bar() {}\n",
		},
		want: map[string]string{
			fooGo:            fooClass,
			"export_test.go": "package p\n\nfunc (Foo) Hook() {}\n",
			fakeTestGo:       "package p\n\ntype fake struct{}\n\nfunc (fake) Bar() {}\n",
		},
	},
	{
		name: "moves trailing comments with a type and a method",
		files: map[string]string{
			aGo: "package p\n\ntype Foo struct{} // note\n\nfunc (Foo) Bar() {} // tail\n",
			bGo: "package p\n\nfunc (Foo) Baz() {} // baz\n",
		},
		want: map[string]string{
			fooGo: "package p\n\ntype Foo struct{} // note\n\nfunc (Foo) Bar() {} // tail\n\nfunc (Foo) Baz() {} // baz\n",
		},
	},
	{
		name: "leaves a class and its methods alone when the class is in a file with a build constraint",
		files: map[string]string{
			aGo: "//go:build linux\n\npackage p\n\ntype Foo struct{}\n\nfunc (Foo) Bar() {}\n",
			bGo: "package p\n\nfunc (Foo) Baz() {}\n",
		},
		want: map[string]string{
			aGo: "//go:build linux\n\npackage p\n\ntype Foo struct{}\n\nfunc (Foo) Bar() {}\n",
			bGo: "package p\n\nfunc (Foo) Baz() {}\n",
		},
		notes: "a.go has a build constraint",
		left:  "a.go:5:6: class Foo belongs in foo.go, not a.go\nb.go:3:12: method Foo.Baz belongs in foo.go with its class\n",
	},
	{
		name: "leaves the classes of a type group with a doc comment that would be emptied",
		files: map[string]string{
			aGo: "package p\n\n// Types are classes.\ntype (\n\tFoo struct{}\n\tBaz struct{}\n)\n\nfunc (Foo) Bar() {}\n\nfunc (Baz) Bar() {}\n",
		},
		want: map[string]string{
			aGo: "package p\n\n// Types are classes.\ntype (\n\tFoo struct{}\n\tBaz struct{}\n)\n\nfunc (Foo) Bar() {}\n\nfunc (Baz) Bar() {}\n",
		},
		notes: "doc comment",
		left:  "a.go:5:2: class Foo belongs in foo.go, not a.go\na.go:6:2: class Baz belongs in baz.go, not a.go\n",
	},
	{
		name: "does not put a declaration in a file of another package",
		files: map[string]string{
			"a_test.go": "package p_test\n\ntype fake struct{}\n\nfunc (fake) Bar() {}\n",
			fakeTestGo:  "package p\n\nvar x int\n",
		},
		want: map[string]string{
			"a_test.go": "package p_test\n\ntype fake struct{}\n\nfunc (fake) Bar() {}\n",
			fakeTestGo:  "package p\n\nvar x int\n",
		},
		notes: "belongs to package p, not p_test",
		left:  "a_test.go:3:6: class fake belongs in fake_test.go, not a_test.go\n",
	},
}

func TestFix(t *testing.T) {
	for _, tt := range fixCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, tt.files)
			code, stdout, stderr := runIn(dir)
			wantCode := 0
			if tt.left != "" {
				wantCode = 1
			}
			if code != wantCode {
				t.Errorf("exit code = %d, want %d; stderr: %s", code, wantCode, stderr)
			}
			if got := strings.ReplaceAll(stdout, dir+string(filepath.Separator), ""); got != tt.left {
				t.Errorf("stdout = %q, want %q", got, tt.left)
			}
			if !strings.Contains(stderr, tt.notes) || (tt.notes == "") != (stderr == "") {
				t.Errorf("stderr = %q, want it to hold %q", stderr, tt.notes)
			}
			got := readTree(t, dir)
			assertTree(t, got, tt.want)
			if tt.left == "" {
				checkCompiles(t, dir)
			}
			again, _, _ := runIn(dir)
			if again != wantCode || !sameTree(got, readTree(t, dir)) {
				t.Errorf("a second run exits %d and changes the tree: %v; want exit %d and no change", again, !sameTree(got, readTree(t, dir)), wantCode)
			}
		})
	}
}

func assertTree(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("files = %v, want only %v", got, want)
	}
	for name, content := range want {
		if got[name] != content {
			t.Errorf("%s =\n%s\nwant\n%s", name, got[name], content)
		}
	}
}

// runIn runs the fix over dir and returns the exit code and both streams.
func runIn(dir string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-fix", dir}, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}
