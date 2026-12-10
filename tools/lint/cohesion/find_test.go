package cohesion_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/tools/lint/cohesion"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/moduletest"
)

const (
	libGo  = "lib/lib.go"
	mainGo = "main.go"

	runMoves   = "lib.go:Run>run.go"
	firstMoves = "lib.go:first>run.go"
	aMoves     = "lib.go:a>run.go"
	bMoves     = "lib.go:b>run.go"
	runOnly    = "package lib\n\nfunc Run() {}\n"
	callOnce   = "package main\n\nimport \"m/lib\"\n\nfunc main() { lib.Run() }\n"
	// use makes the lib package imported and Run used by two funcs, so no case
	// reports it as borrowed.
	use = "package main\n\nimport \"m/lib\"\n\nfunc main() { lib.Run() }\n\nfunc init() { lib.Run() }\n"
)

// moves renders each declaration that has to move as "file:name>target", and a
// finding without moves as its message.
func moves(t *testing.T, findings []cohesion.Finding) []string {
	t.Helper()
	var out []string
	for _, f := range findings {
		if f.Moves == nil {
			out = append(out, f.Message)
			continue
		}
		i := slices.IndexFunc(f.Moves, func(m cohesion.Move) bool {
			return m.Path == f.Pos.Filename && m.Offset == f.Pos.Offset
		})
		if i < 0 {
			t.Fatalf("%s: the finding has no move of its own", f)
		}
		out = append(out, fmt.Sprintf("%s:%s>%s", filepath.Base(f.Pos.Filename), word(f.Message), f.Moves[i].Target))
	}
	slices.Sort(out)
	return out
}

// word is the name the message is about, its second word.
func word(message string) string {
	var first, second int
	for i, r := range message {
		if r != ' ' {
			continue
		}
		if first == 0 {
			first = i
			continue
		}
		second = i
		break
	}
	return message[first+1 : second]
}

var findCases = []struct {
	name  string
	files map[string]string
	want  []string
}{
	{
		name: "two helpers make a unit, wherever they are declared",
		files: map[string]string{
			libGo:      "package lib\n\nfunc Run() { first(); Second() }\n\nfunc first() {}\n",
			"lib/b.go": "package lib\n\n// Second is exported and used only by Run.\nfunc Second() {}\n",
			"lib/a.go": "package lib\n",
			mainGo:     use,
		},
		want: []string{"b.go:Second>run.go", runMoves, firstMoves},
	},
	{
		name:  "one short helper stays",
		files: map[string]string{libGo: "package lib\n\nfunc Run() { first() }\n\nfunc first() {}\n", mainGo: use},
	},
	{
		name: "one helper with many lines",
		files: map[string]string{
			libGo:  "package lib\n\nfunc Run() {\n\tfirst()\n}\n\nfunc first() {\n\t_ = 1\n\t_ = 2\n\t_ = 3\n}\n",
			mainGo: use,
		},
		want: []string{runMoves, firstMoves},
	},
	{
		name: "a shared helper belongs to no unit",
		files: map[string]string{
			libGo:  "package lib\n\nfunc Run() { first(); shared() }\n\nfunc Other() { shared() }\n\nfunc first() {}\n\nfunc shared() {}\n",
			mainGo: use,
		},
	},
	{
		name: "a helper that two helpers share is private to their head",
		files: map[string]string{
			libGo:  "package lib\n\nfunc Run() { a(); b() }\n\nfunc a() { c() }\n\nfunc b() { c() }\n\nfunc c() {}\n",
			mainGo: use,
		},
		want: []string{runMoves, aMoves, bMoves, "lib.go:c>run.go"},
	},
	{
		name: "a helper with a unit of its own leaves the unit around it",
		files: map[string]string{
			"lib/run.go": "package lib\n\nfunc Run() { inner() }\n",
			libGo:        "package lib\n\nfunc inner() { a(); b() }\n\nfunc a() {}\n\nfunc b() {}\n",
			mainGo:       use,
		},
		want: []string{"lib.go:a>inner.go", "lib.go:b>inner.go", "lib.go:inner>inner.go"},
	},
	{
		name: "consts, vars and types go with the unit, a documented group as one",
		files: map[string]string{
			libGo: `package lib

// The limits.
const (
	low  = 1
	high = 2
)

var table = []int{low}

type pair struct{ a, b int }

const shared = 3

func Run() { _ = table; _ = high; _ = pair{}; _ = shared; first(); second() }

func first() {}

func second() {}

func Other() { _ = shared }
`,
			mainGo: use,
		},
		want: []string{
			runMoves, firstMoves, "lib.go:low>run.go",
			"lib.go:pair>run.go", "lib.go:second>run.go", "lib.go:table>run.go",
		},
	},
	{
		name: "the helpers of a type with methods go to its file, which takes no type",
		files: map[string]string{
			"lib/t.go": "package lib\n\ntype T struct{}\n\nfunc (T) M() { a(); b(); _ = pair{} }\n",
			libGo:      "package lib\n\ntype pair struct{}\n\nfunc a() {}\n\nfunc b() {}\n\nfunc Run() { T{}.M() }\n\nfunc Other() { _ = T{} }\n",
			mainGo:     use,
		},
		want: []string{"lib.go:a>t.go", "lib.go:b>t.go"},
	},
	{
		name: "a helper that several types with methods use is private to none of them",
		files: map[string]string{
			"lib/t.go": `package lib

type A struct{}

func (A) M() { first(); second() }

type B struct{}

func (B) M() { first(); second() }

// holder has no methods; only Run uses it.
type holder struct {
	a A
	b B
}
`,
			libGo:  "package lib\n\nfunc first() {}\n\nfunc second() {}\n\nfunc Run() { _ = holder{} }\n",
			mainGo: use,
		},
	},
	{
		name: "a func handed over as a value is part of no unit",
		files: map[string]string{
			libGo: `package lib

var table = []func(){first}

func Run() { _ = table; take(second) }

func take(func()) {}

func first() {}

func second() {}
`,
			mainGo: use,
		},
	},
	{
		name: "a generic helper is called",
		files: map[string]string{
			libGo:  "package lib\n\nfunc Run() { a[int](); (b)() }\n\nfunc a[T any]() {}\n\nfunc b() {}\n",
			mainGo: use,
		},
		want: []string{runMoves, aMoves, bMoves},
	},
	{
		name: "a test is no user",
		files: map[string]string{
			libGo:             "package lib\n\nfunc Run() { a(); b() }\n\nfunc a() {}\n\nfunc b() {}\n",
			"lib/lib_test.go": "package lib\n\nimport \"testing\"\n\nfunc TestIt(*testing.T) { a() }\n",
			mainGo:            use,
		},
		want: []string{runMoves, aMoves, bMoves},
	},
	{
		name: "a func used by one func of another package",
		files: map[string]string{
			libGo:  runOnly,
			mainGo: callOnce,
		},
		want: []string{"exported func Run is used only by main of package main, which it belongs with"},
	},
	{
		name: "funcs of the same name in packages of the same name are two users",
		files: map[string]string{
			libGo:       runOnly,
			"a/main.go": callOnce,
			"b/main.go": callOnce,
		},
	},
	{
		name: "test support is no user from outside",
		files: map[string]string{
			libGo:               runOnly,
			"libtest/helper.go": "package libtest\n\nimport \"m/lib\"\n\nfunc Check() { lib.Run() }\n",
		},
	},
}

func TestFind(t *testing.T) {
	t.Parallel()
	for _, tc := range findCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			findings, err := cohesion.Find(moduletest.Write(t, tc.files), cohesion.Limits{MinHelpers: 2, MinLines: 8})
			if err != nil {
				t.Fatal(err)
			}
			if got := moves(t, findings); !slices.Equal(got, tc.want) {
				t.Errorf("Find = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFind_brokenModule(t *testing.T) {
	t.Parallel()
	dir := moduletest.Write(t, map[string]string{libGo: "package lib\n\nfunc Run() { missing() }\n"})
	if _, err := cohesion.Find(dir, cohesion.Limits{MinHelpers: 2, MinLines: 8}); err == nil {
		t.Error("Find of a package that does not type check succeeded")
	}
}
