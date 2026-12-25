package guard

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const (
	watConfig = ".wat.json"
	readme    = "README.md"
)

func TestWarnExemptions(t *testing.T) {
	s := jsSettings()
	s.Cite = `(AGENTS.md "Exemptions")`
	repo := checks.NewRepo("/repo")

	err := warnExemptions(repo, []branch.Change{
		{Path: watConfig, Old: enabledTrue, New: enabledFalse, OldExists: true, NewExists: true},
		{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true},
		{Path: readme, New: "text", NewExists: true},
		{Path: eslintConfig, Old: `ignores: ["a"]`, New: "ignores: [\"a\",\n\"b\"]", OldExists: true, NewExists: true},
		{Path: "package.json", Old: `"lint": "eslint ."`, New: `"lint": "echo"`, OldExists: true, NewExists: true},
		{Path: srcFile, New: "a();\n" + eslintDisable, NewExists: true},
	}, s)

	want := []checks.Warning{
		{File: watConfig, Line: 1, Message: `adds the weakening value "\"enabled\": false,", which may switch off or loosen a check (AGENTS.md "Exemptions")`},
		{File: prettierIgnore, Message: `the branch changed a protected file, which may weaken what the file controls (AGENTS.md "Exemptions")`},
		{File: eslintConfig, Line: 2, Message: `adds "b" near a skip list, so a check may no longer judge what it names (AGENTS.md "Exemptions")`},
		{File: "package.json", Message: `no longer holds "eslint .", so a check may cover less than before (AGENTS.md "Exemptions")`},
		{File: srcFile, Line: 2, Message: `adds the inline exemption "// eslint-disable", which may hide a problem that the change caused (AGENTS.md "Exemptions")`},
	}
	if got := repo.Warnings(); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Warnings = %q, %v, want %q", got, err, want)
	}
}

func TestWarnExemptions_aPatternThatDoesNotCompileIsAnError(t *testing.T) {
	if err := warnExemptions(checks.NewRepo("/repo"), nil, exemptionSettings{Inline: []string{"("}}); err == nil {
		t.Fatal("error = nil")
	}
}
