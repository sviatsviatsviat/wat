package e2e_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	decisionsTOML = "decisions.toml"
	record        = "docs/decisions/0001-x.md"
	recordText    = "# X\n"
)

// decisionsRepo returns a branchRepo whose main branch holds an accepted
// decision record, with the settings of the decisions module.
func decisionsRepo(t *testing.T, settings string) string {
	t.Helper()
	return branchRepo(t, decisionsTOML, settings, map[string]string{record: recordText})
}

func TestWatHook_decisionsAsksBeforeAnEditOfAnAcceptedRecord(t *testing.T) {
	binary := buildWat(t)
	dir := decisionsRepo(t, "[hooks]\ncite = '(AGENTS.md \"Decisions\")'\n")
	edit := func(name string) (string, string, int) {
		return claudeHook(t, binary, dir, hookPreTool, map[string]any{
			toolNameKey:  toolEdit,
			toolInputKey: map[string]any{filePathKey: filepath.Join(dir, filepath.FromSlash(name)), oldStringKey: "X", newStringKey: "Y"},
		})
	}

	stdout, stderr, code := edit(record)
	decision, reason := permissionOf(t, stdout, stderr, code)
	want := "Decision guard: " + record + " is an accepted decision record. Changing it needs the user's consent. (AGENTS.md \"Decisions\")"
	if decision != decisionAsk || reason != want {
		t.Fatalf("decision = %q, reason = %q, want an ask with %q", decision, reason, want)
	}

	// A record the branch is drafting is not accepted yet.
	writeTree(t, dir, map[string]string{"docs/decisions/0002-y.md": recordText})
	stdout, stderr, code = edit("docs/decisions/0002-y.md")
	silent(t, "a draft", stdout, stderr, code)
}

func TestWatHook_decisionsStopBlocksOnce(t *testing.T) {
	binary := buildWat(t)
	dir := decisionsRepo(t, "")
	writeTree(t, dir, map[string]string{record: "# Y\n", "docs/decisions/0002-y.md": recordText})
	stop := func() (string, string, int) {
		return claudeHook(t, binary, dir, hookStop, map[string]any{"stop_hook_active": false})
	}

	stdout, stderr, code := stop()
	decision, reason := blockOf(t, stdout, stderr, code)
	want := "Decision check: since main, this branch changed accepted decision records:\n- a change to the accepted decision record " + record + "\n"
	if decision != "block" || !strings.HasPrefix(reason, want) || strings.Contains(reason, "0002") {
		t.Fatalf("decision = %q, reason = %q, want a block that starts with %q and names no draft", decision, reason, want)
	}

	stdout, stderr, code = stop()
	silent(t, "second stop", stdout, stderr, code)
}
