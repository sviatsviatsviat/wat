package dependencies

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

func TestWarnAdded(t *testing.T) {
	s := addedSettings{Cite: "(AGENTS.md)", Manifest: []manifestEntry{{Glob: packageJSON, JSONKeys: jsKeys}, {Glob: goModFile, Line: goModLine}}}
	repo := checks.NewRepo("/repo")

	err := warnAdded(repo, []branch.Change{
		{Path: "README.md", New: "github.com/a/b v1.0.0\n", NewExists: true},
		{Path: goModFile, Old: "module x\n", New: "module x\nrequire github.com/a/b v1.0.0\n", OldExists: true, NewExists: true},
		{Path: "web/package.json", New: "{\"dependencies\":{\n\"c\\n::error::x\":\"1\"}}", NewExists: true},
	}, s)

	want := []checks.Warning{
		{File: goModFile, Line: 2, Message: `adds the dependency "github.com/a/b", which the project may not need (AGENTS.md)`},
		{File: "web/package.json", Line: 2, Message: `adds the dependency "c\n::error::x", which the project may not need (AGENTS.md)`},
	}
	if got := repo.Warnings(); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Warnings = %q, %v, want %q", got, err, want)
	}
}

func TestWarnAdded_failures(t *testing.T) {
	change := []branch.Change{{Path: packageJSON, New: "{", NewExists: true}}
	unreadable := addedSettings{Manifest: []manifestEntry{{Glob: packageJSON, JSONKeys: jsKeys}}}
	if err := warnAdded(checks.NewRepo("/repo"), change, unreadable); err == nil || !strings.HasPrefix(err.Error(), `"package.json": read the JSON manifest: `) {
		t.Errorf("a manifest that does not parse: error = %v, want one that names it", err)
	}
	unvalidated := addedSettings{Manifest: []manifestEntry{{Glob: goModFile, Line: "("}}}
	if err := warnAdded(checks.NewRepo("/repo"), nil, unvalidated); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
}
