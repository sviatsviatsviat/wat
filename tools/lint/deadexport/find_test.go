package deadexport_test

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/tools/lint/deadexport"
)

// module writes files, by slash-separated path, as a module named m.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module m\n\ngo 1.27\n"
	fsys := fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	if err := os.CopyFS(dir, fsys); err != nil {
		t.Fatal(err)
	}
	return dir
}

// names renders the findings as "kind name".
func names(findings []deadexport.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Kind+" "+f.Name)
	}
	slices.Sort(out)
	return out
}

const (
	libFile = "lib/lib.go"
	never   = "method Never"
)

const mainFile = "package main\n\nimport \"m/lib\"\n\nfunc main() { lib.Run() }\n"

var findCases = []struct {
	name  string
	files map[string]string
	want  []string
}{
	{
		name: "names only tests use and names nothing uses",
		files: map[string]string{
			libFile: `package lib

const Tested, Dead = 1, 2

var Var int

type T struct{ Field int }

func (T) Method() {}

func Recursive() { Recursive() }

func Run() {}
`,
			"lib/lib_test.go": "package lib\n\nimport \"testing\"\n\nfunc TestIt(*testing.T) { _ = Tested }\n",
		},
		want: []string{"const Dead", "const Tested", "field Field", "func Recursive", "method Method", "type T", "var Var"},
	},
	{
		name: "interfaces",
		files: map[string]string{libFile: `package lib

import "fmt"

type Doer interface {
	Do()
	Never()
}

type impl struct{}

func (impl) Do()            {}
func (impl) Never()         {}
func (impl) String() string { return "" }
func (impl) Other()         {}

type constrained[T any] interface{ Join(T) T }

type list struct{}

func (list) Join(l list) list { return l }

func join[T constrained[T]](v T) T { return v.Join(v) }

type embedded struct{}

func (embedded) Do()    {}
func (embedded) Never() {}

type outer struct{ embedded }

func Run() {
	var d Doer = impl{}
	d.Do()
	d = outer{}
	fmt.Println(join(list{}), d)
}
`},
		want: []string{never, never, never, "method Other"},
	},
	{
		name: "fields written by an encoder or an unkeyed literal",
		files: map[string]string{libFile: `package lib

import "encoding/json"

type wire struct {
	Name  string ` + "`json:\"name\"`" + `
	Items []item
	Skip  int ` + "`json:\"-\"`" + `
}

type item struct{ ID int }

type pair struct{ Left, Right int }

type decoded struct{ Unread int }

func Run() {
	_, _ = json.Marshal([]wire{})
	_ = pair{1, 2}
	_ = json.Unmarshal(nil, &decoded{})
}
`},
		want: []string{"field Skip", "field Unread"},
	},
	{
		name: "test support and unimported packages",
		files: map[string]string{
			libFile:                "package lib\n\nfunc Run() {}\n\nfunc ForTests() {}\n",
			"libtest/libtest.go":   "package libtest\n\nimport \"m/lib\"\n\nfunc Helper() { lib.ForTests() }\n",
			"orphan/orphan.go":     "package orphan\n\ntype event struct{}\n\nfunc use() { _ = event{} }\n",
			"overview/doc.go":      "// Package overview has no declarations.\npackage overview\n",
			"overview/doc_test.go": "package overview_test\n",
		},
		want: []string{"func ForTests", "package orphan"},
	},
}

func TestFind(t *testing.T) {
	for _, tt := range findCases {
		t.Run(tt.name, func(t *testing.T) {
			tt.files["main.go"] = mainFile

			found, err := deadexport.Find(module(t, tt.files))

			if err != nil {
				t.Fatal(err)
			}
			if got := names(found); !slices.Equal(got, tt.want) {
				t.Fatalf("findings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFind_skip(t *testing.T) {
	dir := module(t, map[string]string{
		"main.go":        mainFile,
		libFile:          "package lib\n\nfunc Run() {}\n\nfunc Dead() {}\n",
		"api/api.go":     "package api\n\nfunc Dead() {}\n",
		"api/sub/sub.go": "package sub\n\nfunc Dead() {}\n",
	})

	found, err := deadexport.Find(dir, "api")

	if err != nil {
		t.Fatal(err)
	}
	if got := names(found); !slices.Equal(got, []string{"func Dead"}) {
		t.Fatalf("findings = %q, want only lib's", got)
	}
	if _, err := deadexport.Find(dir, "gone"); err == nil || !strings.Contains(err.Error(), "skip gone: no package there") {
		t.Fatalf("stale skip error = %v", err)
	}
}

func TestFind_typeErrorFails(t *testing.T) {
	dir := module(t, map[string]string{"main.go": "package main\n\nfunc main() { missing() }\n"})

	if _, err := deadexport.Find(dir); err == nil {
		t.Fatal("Find = nil error, want the type error")
	}
}
