package decisions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	accepted   = "docs/decisions/0001-a.md"
	draft      = "docs/decisions/0002-draft.md"
	askText    = " is an accepted decision record. Changing it needs the user's consent."
	citeText   = `(AGENTS.md "Decisions")`
	filePath   = "file_path"
	mainBranch = "main"
	readme     = "README.md"
	recordA    = "# A\n"
	recordB    = "# B\n"
)

func writeEvent(path string) pretool.Event {
	return consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(fmt.Sprintf("%s/%s", consenttest.RepoRoot, path)), "content": "x"})
}

// holds returns an existsFunc for a base that holds exactly the files.
func holds(files ...string) existsFunc {
	return func(_ context.Context, _, _, rel string) (bool, error) {
		for _, f := range files {
			if f == rel {
				return true, nil
			}
		}
		return false, nil
	}
}

func TestPreToolRun(t *testing.T) {
	noBase := func(context.Context, string, string, string) (bool, error) { return false, branch.ErrNoBase }
	onDisk := func(_, rel string) bool { return rel == draft }
	withCite := settingtest.New[guardSettings]()
	withCite.Cite = citeText
	edit := func(path string) pretool.Event { return consenttest.Edit(path, "a", "b") }
	tests := []struct {
		name     string
		settings *guardSettings
		exists   existsFunc
		event    pretool.Event
		want     string
	}{
		{name: "an Edit of an accepted record", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: edit(accepted), want: "Decision guard: " + accepted + askText},
		{name: "a Write of an accepted record", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: writeEvent(accepted), want: "Decision guard: " + accepted + askText},
		{name: "the reason ends with the cite", settings: withCite, exists: holds(accepted), event: edit(accepted), want: "Decision guard: " + accepted + askText + " " + citeText},
		{name: "a record that is not accepted yet", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: edit(draft)},
		{name: "a record on disk when base resolves to nothing", settings: settingtest.New[guardSettings](), exists: noBase, event: edit(draft), want: "Decision guard: " + draft + askText},
		{name: "a new record when base resolves to nothing", settings: settingtest.New[guardSettings](), exists: noBase, event: edit("docs/decisions/0003-new.md")},
		{name: "a file that is not a record", settings: settingtest.New[guardSettings](), exists: holds(readme), event: edit(readme)},
		{name: "a shell command", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: consenttest.ToolEvent("Bash", map[string]any{"command": "rm " + accepted})},
		{name: "another tool", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: consenttest.ToolEvent("Read", map[string]any{filePath: consenttest.Abs(consenttest.RepoRoot + "/" + accepted)})},
		{name: "a file outside the repository", settings: settingtest.New[guardSettings](), exists: holds(accepted), event: consenttest.ToolEvent("Edit", map[string]any{filePath: consenttest.Abs("/elsewhere/" + accepted), "old_string": "a", "new_string": "b"})},
	}
	for _, tt := range tests {
		consenttest.AssertAsk(t, tt.name, preToolRun(tt.settings, tt.exists, onDisk), tt.event, tt.want)
	}
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(context.Context, string, string, string) (bool, error) { return false, boom }
	never := func(context.Context, string, string, string) (bool, error) {
		t.Error("git ran")
		return false, nil
	}
	present := func(string, string) bool { return true }
	edit := consenttest.Edit(accepted, "a", "b")

	defaults := settingtest.New[guardSettings]()

	if _, err := preToolRun(defaults, failing, present)(context.Background(), consenttest.Env{}, edit); !errors.Is(err, boom) {
		t.Errorf("a git failure: error = %v, want %v", err, boom)
	}
	// A guard with no record to look for runs no git.
	off := &guardSettings{Base: mainBranch}
	if got, err := preToolRun(off, never, present)(context.Background(), consenttest.Env{}, edit); got != nil || err != nil {
		t.Errorf("empty records: result = %+v, error = %v, want no opinion", got, err)
	}
	// A file that is not a record runs no git either.
	other := consenttest.Edit(readme, "a", "b")
	if got, err := preToolRun(defaults, never, present)(context.Background(), consenttest.Env{}, other); got != nil || err != nil {
		t.Errorf("another file: result = %+v, error = %v, want no opinion", got, err)
	}
}

func TestOnDisk(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !onDisk(root, "a.md") || onDisk(root, "b.md") {
		t.Errorf("onDisk(a.md) = %v, onDisk(b.md) = %v, want true and false", onDisk(root, "a.md"), onDisk(root, "b.md"))
	}
}

func TestStopRun_blocksOnceThenStaysQuiet(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{
		{Path: accepted, Old: recordA, New: recordB, OldExists: true, NewExists: true},
		{Path: draft, New: "# Draft\n", NewExists: true},
		{Path: readme, Old: "a\n", New: "b\n", OldExists: true, NewExists: true},
	}}
	s := settingtest.New[guardSettings]()
	s.Cite = citeText
	// The Stop and SubagentStop hooks run the same function.
	run := subagentstop.Run(stopRun(s, func(string) consent.Repo { return repo }))
	want := `Decision check: since main, this branch changed accepted decision records:
- a change to the accepted decision record ` + accepted + `
Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. ` + citeText
	consenttest.AssertBlocksOnce(t, run, stop.Event{Turn: &model.TurnEnd{}}, repo, moduleName, want, "a change to the accepted decision record "+accepted+"\n")
}

func TestStopRun_reportsADeletedRecord(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{{Path: accepted, Old: recordA, OldExists: true}}}
	run := stopRun(settingtest.New[guardSettings](), func(string) consent.Repo { return repo })
	got, err := run(context.Background(), consenttest.Env{}, stop.Event{Turn: &model.TurnEnd{}})
	if err != nil || got == nil || got.FollowUp == "" {
		t.Fatalf("result = %+v, %v, want a follow-up for the deleted record", got, err)
	}
}

func TestStopRun_noOpinion(t *testing.T) {
	changed := []branch.Change{{Path: accepted, Old: recordA, New: recordB, OldExists: true, NewExists: true}}
	added := []branch.Change{{Path: draft, New: "# Draft\n", NewExists: true}}
	tests := []struct {
		name    string
		s       *guardSettings
		turn    model.TurnEnd
		changes []branch.Change
		git     bool
	}{
		{name: "a stop that a hook already continued", s: settingtest.New[guardSettings](), turn: model.TurnEnd{StopHookActive: true}, changes: changed},
		{name: "a stop in a Cursor loop", s: settingtest.New[guardSettings](), turn: model.TurnEnd{LoopCount: 1}, changes: changed},
		{name: "settings with no record", s: &guardSettings{Base: mainBranch}, changes: changed},
		{name: "only an added record", s: settingtest.New[guardSettings](), changes: added, git: true},
	}
	for _, tt := range tests {
		newRun := func(newRepo func(string) consent.Repo) stop.Run { return stopRun(tt.s, newRepo) }
		consenttest.AssertQuiet(t, tt.name, newRun, stop.Event{Turn: &tt.turn}, tt.changes, tt.git)
	}
}

func TestStopRun_missingBaseIsAnError(t *testing.T) {
	consenttest.AssertMissingBase(t, func(newRepo func(string) consent.Repo) stop.Run {
		return stopRun(settingtest.New[guardSettings](), newRepo)
	})
}
