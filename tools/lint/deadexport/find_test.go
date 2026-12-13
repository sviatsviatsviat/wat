package deadexport_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/tools/lint/deadexport"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/moduletest"
)

func names(findings []deadexport.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, fmt.Sprintf("%s %s", f.Kind, f.Name))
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

type joined interface{ Unwrap() []error }

type wrapper struct{}

func (wrapper) Error() string { return "" }
func (wrapper) Unwrap() error { return nil }

type keyed[K comparable] interface{ Keys(map[K]bool) }

type set struct{}

func (set) Keys(map[string]bool) {}

func keys[S keyed[string]](s S) { s.Keys(nil) }

func Run() {
	keys(set{})
	var err error = wrapper{}
	if j, ok := err.(joined); ok {
		j.Unwrap()
	}
	var d Doer = impl{}
	d.Do()
	d = outer{}
	fmt.Println(join(list{}), d)
}
`},
		want: []string{never, never, never, "method Other", "method Unwrap"},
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
		name: "commands that Kong fills and runs",
		files: map[string]string{libFile: `package lib

type cli struct {
	Build buildCmd ` + "`cmd:\"\"`" + `
	Skip  int
}

type buildCmd struct{}

func (buildCmd) Run() error { return nil }
func (buildCmd) Other()     {}

func Run() { _ = cli{} }
`},
		want: []string{"field Skip", "method Other"},
	},
	{
		name: "funcs, constants and variables that only their package uses",
		files: map[string]string{libFile: `package lib

const Own = 1

var Shared = Own

func Helper() int { return Shared }

type T struct{ Field int }

func (T) Method() {}

func Run() {
	t := T{Field: Helper()}
	t.Method()
	_ = t.Field
}
`},
		want: []string{"const Own", "func Helper", "var Shared"},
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

			found, err := deadexport.Find(moduletest.Write(t, tt.files))

			if err != nil {
				t.Fatal(err)
			}
			if got := names(found); !slices.Equal(got, tt.want) {
				t.Fatalf("findings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFind_typeErrorFails(t *testing.T) {
	dir := moduletest.Write(t, map[string]string{"main.go": "package main\n\nfunc main() { missing() }\n"})

	if _, err := deadexport.Find(dir); err == nil {
		t.Fatal("Find = nil error, want the type error")
	}
}
