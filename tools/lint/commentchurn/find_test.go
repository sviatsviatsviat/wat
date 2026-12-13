package commentchurn_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/tools/lint/commentchurn"
)

const wantAdvice = "likely a defect: a comment that goes stale while its code does not change describes implementation, not the contract. " +
	"Revert it if the old wording is still true; otherwise state only the contract and report what made the old wording wrong"

const base = `package p

// F does a thing.
func F() int { return 1 }

// G stays.
func G() {}
`

const (
	source   = "a/a.go"
	overview = "a/doc.go"
	other    = "a/b.go"
)

const (
	reworded  = "package p\n\n// F does the thing.\nfunc F() int { return 1 }\n\n// G stays.\nfunc G() {}\n"
	changed   = "package p\n\n// F does the thing.\nfunc F() int { return 1 }\n\n// G stays.\nfunc G() { F() }\n"
	justified = "package p\n\n// F returns two.\nfunc F() int { return 2 }\n\n// G stays.\nfunc G() {}\n"
)

var findCases = []struct {
	name    string
	changes []commentchurn.Change
	want    []commentchurn.Finding
}{
	{
		name:    "only comments are reported at the first changed line",
		changes: []commentchurn.Change{change(source, base, reworded)},
		want: []commentchurn.Finding{{Path: source, Line: 3,
			Message: "only comments changed; " + wantAdvice}},
	},
	{
		name:    "only a comment at the end removed",
		changes: []commentchurn.Change{change(source, "package p\n\nfunc F() {}\n\n// end\n", "package p\n\nfunc F() {}\n")},
		want: []commentchurn.Finding{{Path: source, Line: 3,
			Message: "only comments changed; " + wantAdvice}},
	},
	{
		name:    "reworded beside a code change",
		changes: []commentchurn.Change{change(source, base, changed)},
		want: []commentchurn.Finding{{Path: source, Line: 3,
			Message: "comment of F changed, its code did not; " + wantAdvice}},
	},
	{
		name:    "reworded with its code",
		changes: []commentchurn.Change{change(source, base, justified)},
	},
	{
		name: "moved to another file and reworded",
		changes: []commentchurn.Change{
			{Path: source, Old: []byte("package p\n\n// F does a thing.\nfunc F() {}\n")},
			{Path: other, New: []byte("package p\n\n// F moved.\nfunc F() {}\n")},
		},
		want: []commentchurn.Finding{{Path: other, Line: 3,
			Message: "comment of F changed, its code did not; " + wantAdvice}},
	},
	{
		name: "package overviews are listed together",
		changes: []commentchurn.Change{
			change(overview, "// Package a is one.\npackage a\n", "// Package a is two.\npackage a\n"),
			change("b/doc.go", "// Package b is one.\npackage b\n", "// Package b is two.\npackage b\n"),
		},
		want: []commentchurn.Finding{{
			Message: "only package overviews changed: a/doc.go, b/doc.go; " + wantAdvice}},
	},
	{
		name: "an overview's package clause is not matched with an added one",
		changes: []commentchurn.Change{
			change(overview, "// Package a is one.\npackage a\n", "// Package a is two.\npackage a\n"),
			{Path: other, New: []byte("package a\n")},
		},
		want: []commentchurn.Finding{{
			Message: "only package overviews changed: a/doc.go; " + wantAdvice}},
	},
	{
		name: "a directive is code",
		changes: []commentchurn.Change{change(source,
			"package p\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar s string\n",
			"package p\n\nimport _ \"embed\"\n\n//go:embed b.txt\nvar s string\n")},
	},
	{
		name: "an example's output is code",
		changes: []commentchurn.Change{change("a/a_test.go",
			"package p\n\nfunc ExampleF() {\n\tprintln(1)\n\t// Output:\n\t// 1\n}\n",
			"package p\n\nfunc ExampleF() {\n\tprintln(1)\n\t// Output:\n\t// 2\n}\n")},
	},
	{
		name: "a changed overview with long sections",
		changes: []commentchurn.Change{{Path: overview, New: []byte(fmt.Sprintf(
			"// Package a %s\n//\n// # Use\n//\n// %s\n//\n//\t%s\n//\n// # Short\n//\n// Fine.\npackage a\n",
			strings.Repeat("word ", 59), strings.Repeat("word ", 61), strings.Repeat("code ", 99)))}},
		want: []commentchurn.Finding{
			{Path: overview, Line: 1, Message: "opening section of the package overview has 61 words of prose, more than 60; cut it"},
			{Path: overview, Line: 1, Message: `"Use" section of the package overview has 61 words of prose, more than 60; cut it`},
		},
	},
	{
		name: "an unchanged long overview",
		changes: []commentchurn.Change{change(overview,
			fmt.Sprintf("// Package a %s\npackage a\n", strings.Repeat("word ", 70)),
			fmt.Sprintf("// Package a %s\npackage a\n\nfunc F() {}\n", strings.Repeat("word ", 70)))},
	},
	{
		name:    "formatting alone",
		changes: []commentchurn.Change{change(source, "package p\nfunc F() {}\n", "package p\n\nfunc F() {\n}\n")},
	},
}

func TestFind(t *testing.T) {
	for _, tc := range findCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := commentchurn.Find(tc.changes)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Find() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFind_reportsAFileThatDoesNotParse(t *testing.T) {
	if _, err := commentchurn.Find([]commentchurn.Change{change("a.go", "package p\n", "package\n")}); err == nil {
		t.Fatal("Find() accepted a file that does not parse")
	}
}

func change(path, old, updated string) commentchurn.Change {
	return commentchurn.Change{Path: path, Old: []byte(old), New: []byte(updated)}
}
