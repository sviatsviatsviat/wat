package decisions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

func TestWarnAccepted(t *testing.T) {
	s := defaultAcceptedSettings()
	s.Cite = `(AGENTS.md "Decisions")`
	repo := checks.NewRepo("/repo")

	warnAccepted(repo, []branch.Change{
		{Path: "main.go", Old: "a", New: "b", OldExists: true, NewExists: true},
		{Path: "docs/decisions/0001-a.md", Old: "# A\n", New: "# B\n", OldExists: true, NewExists: true},
		{Path: "docs/decisions/0002-b.md", Old: "# B\n", OldExists: true},
		{Path: "docs/decisions/0003-draft.md", New: "# C\n", NewExists: true},
	}, s)

	want := []checks.Warning{
		{File: "docs/decisions/0001-a.md", Message: `the branch changed an accepted decision record, which may alter a decision without a new one (AGENTS.md "Decisions")`},
		{File: "docs/decisions/0002-b.md", Message: `the branch deleted an accepted decision record, which may drop a decision that still holds (AGENTS.md "Decisions")`},
	}
	if got := repo.Warnings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Warnings = %q, want %q", got, want)
	}
}
