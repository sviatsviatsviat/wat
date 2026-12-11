package e2e_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	record     = "docs/decisions/0001-x.md"
	recordText = "# X\n"
)

// decisionsRepo returns a branchRepo whose main branch holds an accepted
// decision record, with the settings of the decisions module.
func decisionsRepo(t *testing.T, settings string) string {
	t.Helper()
	return branchRepo(t, map[string]string{moduleDecisions: settings}, map[string]string{record: recordText})
}

func TestWatHook_decisionsAsksBeforeAnEditOfAnAcceptedRecord(t *testing.T) {
	binary := buildWat(t)
	dir := decisionsRepo(t, `{"hooks": {"cite": "(AGENTS.md \"Decisions\")"}}`)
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
	dir := decisionsRepo(t, "{}")
	writeTree(t, dir, map[string]string{record: "# Y\n", "docs/decisions/0002-y.md": recordText})
	stop := func() (string, string, int) {
		return claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: false})
	}

	stdout, stderr, code := stop()
	decision, reason := blockOf(t, stdout, stderr, code)
	want := "Decision check: since main, this branch changed accepted decision records:\n- a change to the accepted decision record " + record + "\n"
	if decision != decisionBlock || !strings.HasPrefix(reason, want) || strings.Contains(reason, "0002") {
		t.Fatalf("decision = %q, reason = %q, want a block that starts with %q and names no draft", decision, reason, want)
	}

	stdout, stderr, code = stop()
	silent(t, "second stop", stdout, stderr, code)
}

func TestWatHook_decisionsAndExemptionsStopJoinTheirReasonsInOneBlock(t *testing.T) {
	binary := buildWat(t)
	dir := branchRepo(t, map[string]string{moduleDecisions: "{}", moduleExemptions: jsExemptions, moduleFiles: filesSizeOn}, map[string]string{record: recordText})
	writeTree(t, dir, map[string]string{record: "# Y\n", watConfigFile: watConfig(t, map[string]string{moduleDecisions: "{}", moduleExemptions: jsExemptions, moduleFiles: filesSizeOff})})

	stdout, stderr, code := claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: false})
	decision, reason := blockOf(t, stdout, stderr, code)
	decisionsAt := strings.Index(reason, "Decision check: since main")
	exemptionsAt := strings.Index(reason, "Exemption check: since main")
	if decision != decisionBlock || decisionsAt != 0 || exemptionsAt < 0 || !strings.Contains(reason, "\n\nExemption check:") {
		t.Fatalf("decision = %q, reason = %q, want one block with the decisions message, a blank line, then the exemptions message", decision, reason)
	}
	if !strings.Contains(reason, record) || !strings.Contains(reason, "a weakening value in .wat.json") {
		t.Fatalf("reason = %q, want both findings", reason)
	}
}
