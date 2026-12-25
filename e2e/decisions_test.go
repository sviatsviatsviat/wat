package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatCheck_decisionsWarnOfAcceptedRecords(t *testing.T) {
	binary := buildWat(t)
	const recordText = "# X\n"
	dir := branchRepo(t, map[string]string{moduleDecisions: `{"records": {"enabled": false}, "accepted": {"cite": "(AGENTS.md)"}}`}, map[string]string{
		"docs/decisions/0001-x.md": recordText,
		"docs/decisions/0002-y.md": recordText,
	})
	writeTree(t, dir, map[string]string{
		"docs/decisions/0001-x.md": "# Y\n",
		// A record the branch is drafting is not accepted yet.
		"docs/decisions/0003-z.md": recordText,
	})
	if err := os.Remove(filepath.Join(dir, "docs", "decisions", "0002-y.md")); err != nil {
		t.Fatal(err)
	}

	want := strings.Join([]string{
		"decisions.accepted: warning: docs/decisions/0001-x.md: the branch changed an accepted decision record, which may alter a decision without a new one (AGENTS.md)",
		"decisions.accepted: warning: docs/decisions/0002-y.md: the branch deleted an accepted decision record, which may drop a decision that still holds (AGENTS.md)",
		"",
	}, "\n")
	if got := checkOutput(t, binary, dir); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}
