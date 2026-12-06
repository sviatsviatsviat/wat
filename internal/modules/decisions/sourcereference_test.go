package decisions

import (
	"slices"
	"testing"
)

const (
	storeRef   = "../../app/store.ts"
	helpersRef = "./helpers.js"
	lineRef    = "main.py:42"
	mainPy     = "main.py"
	srcDir     = "src/"
)

func TestReferencesIn(t *testing.T) {
	cases := map[string][]string{
		lineRef:                          {lineRef},
		"main.py:42x":                    {mainPy},
		"main.py: see":                   {mainPy},
		"main.py:":                       {mainPy},
		"a.go, b.rs and c.kt.":           {"a.go", "b.rs", "c.kt"},
		"see main.go.":                   {"main.go"},
		"main.pyc":                       nil,
		"main.js/x":                      nil,
		"foo.js.bak":                     nil,
		"foo.js.ts":                      {"foo.js.ts"},
		"foo.js-bar":                     {"foo.js"},
		"foo.js@1":                       {"foo.js"},
		helpersRef:                       {helpersRef},
		storeRef:                         {storeRef},
		"x/y.test.tsx":                   {"x/y.test.tsx"},
		"a.cpp a.hpp a.c a.h a.cs a.sh":  {"a.cpp", "a.hpp", "a.c", "a.h", "a.cs", "a.sh"},
		"a.cppx a.json a.html a.mdx":     nil,
		"package.json go.mod README.md":  nil,
		"e.g. and i.e.":                  nil,
		".js":                            nil,
		"-.js":                           {"-.js"},
		srcDir:                           {srcDir},
		"src/control/.":                  {"src/control/"},
		"src/..":                         {srcDir},
		"(src/a/b.ts)":                   {"src/a/b.ts"},
		"/src/a":                         {"src/a"},
		"xsrc/a -src/a _src/a":           nil,
		"src":                            nil,
		"a src/x and src/y/":             {"src/x", "src/y/"},
		"one.sql\ntwo.php":               {"one.sql", "two.php"},
		"héllo.go":                       {"llo.go"},
		"path/to/file.ts:7 and file.ts:": {"path/to/file.ts:7", "file.ts"},
	}
	for text, want := range cases {
		if got := referencesIn(text); !slices.Equal(got, want) {
			t.Errorf("referencesIn(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestSourceReferences(t *testing.T) {
	text := "Node.js and x.js are technologies, but main.py is a file. `y.js` and [z](z.js) are not, nor is `src/a`.\n" +
		"```\nsrc/a\n```\n"
	want := []string{"y.js", "z.js", "src/a", mainPy}
	if got := sourceReferences(text); !slices.Equal(got, want) {
		t.Fatalf("sourceReferences = %q, want %q", got, want)
	}
}
