package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestStopRun_blocksOnceThenStaysQuiet(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{
		{Path: watConfig, Old: enabledTrue, New: enabledFalse, OldExists: true, NewExists: true},
		{Path: "docs/a.md", New: "text\n", NewExists: true},
	}}
	s := newSettings()
	s.Cite = cite
	env := consenttest.Env()
	newRepo := func(root string) consent.Repo {
		if root != env.Root {
			t.Errorf("repository opened at %q, want %q", root, env.Root)
		}
		return repo
	}
	// The Stop and SubagentStop hooks run the same function.
	run := portable.SubagentStopRun(stopRun(s, newRepo))
	event := portable.StopEvent{Turn: &portable.TurnEnd{}}

	want := `Guard check: the work tree has uncommitted changes that need the user's consent:
- a weakening value in .wat.json: "enabled": false,
Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. ` + cite
	consenttest.AssertBlocksOnce(t, run, event, repo, moduleName, want, ".wat.json 8b7c218c0591d34d01f5dacd00ad8323632b5a338691384855e1333759632d3b\n")

	repo.Result = append(repo.Result, branch.Change{Path: claudeSettings, Old: `{"command": "wat hook --agent claude --event Stop"}`, OldExists: true})
	got, err := run(context.Background(), env, event)
	if err != nil || got == nil || !strings.Contains(got.FollowUp, `- the change removes "wat hook --agent claude --event Stop" from .claude/settings.json`) || strings.Contains(got.FollowUp, "enabled") {
		t.Fatalf("stop with a new finding = %+v, %v, want only the new finding", got, err)
	}
}

func TestStopRun_reportsAChangedProtectedFileAgain(t *testing.T) {
	change := func(text string) []branch.Change {
		return []branch.Change{{Path: prettierIgnore, Old: distDir, New: text, OldExists: true, NewExists: true}}
	}
	repo := &consenttest.Repo{State: t.TempDir(), Result: change("dist\nobj\n")}
	run := stopRun(jsSettings(), func(string) consent.Repo { return repo })
	event := portable.StopEvent{Turn: &portable.TurnEnd{}}

	got, err := run(context.Background(), consenttest.Env(), event)
	if err != nil || got == nil || !strings.Contains(got.FollowUp, "- "+protectedReason+"\n") {
		t.Fatalf("first stop = %+v, %v, want the protected file", got, err)
	}
	if got, err := run(context.Background(), consenttest.Env(), event); got != nil || err != nil {
		t.Fatalf("stop of the same content = %+v, %v, want no opinion", got, err)
	}
	repo.Result = change("dist\nout\n")
	got, err = run(context.Background(), consenttest.Env(), event)
	if err != nil || got == nil || !strings.Contains(got.FollowUp, "- "+protectedReason+"\n") {
		t.Fatalf("stop of other content = %+v, %v, want the protected file again", got, err)
	}
}

func TestStopRun_noOpinion(t *testing.T) {
	changes := []branch.Change{{Path: watConfig, Old: enabledTrue, New: enabledFalse}}
	tests := []struct {
		name  string
		s     *hookSettings
		event portable.StopEvent
	}{
		{name: "a stop that a hook already continued", s: newSettings(), event: portable.StopEvent{Turn: &portable.TurnEnd{StopHookActive: true}}},
		{name: "a stop in a Cursor loop", s: newSettings(), event: portable.StopEvent{Turn: &portable.TurnEnd{LoopCount: 1}}},
		{name: "settings with nothing to look for", s: &hookSettings{}, event: portable.StopEvent{Turn: &portable.TurnEnd{}}},
	}
	for _, tt := range tests {
		newRun := func(newRepo func(string) consent.Repo) portable.StopRun { return stopRun(tt.s, newRepo) }
		consenttest.AssertQuiet(t, tt.name, newRun, tt.event, changes, false)
	}
}

func TestStopRun_missingHeadIsAnError(t *testing.T) {
	consenttest.AssertMissingBase(t, func(newRepo func(string) consent.Repo) portable.StopRun {
		return stopRun(newSettings(), newRepo)
	})
}

func TestFollowUp_withoutFindingsWritesNoState(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{{Path: readme, New: plainText, NewExists: true}}}
	if got, err := followUp(context.Background(), repo, mustRule(t, newSettings()), "", moduleName); got != "" || err != nil {
		t.Fatalf("followUp = %q, %v, want nothing", got, err)
	}
	if _, err := os.Stat(filepath.Join(repo.State, "wat")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a state directory was written: %v", err)
	}
}

func TestFollowUp_gitFails(t *testing.T) {
	boom := errors.New("boom")
	r := mustRule(t, newSettings())
	if got, err := followUp(context.Background(), &consenttest.Repo{Err: boom}, r, "", moduleName); got != "" || !errors.Is(err, boom) {
		t.Fatalf("followUp = %q, %v, want %v", got, err, boom)
	}
}

func TestFollowUp_missingHeadIsAnError(t *testing.T) {
	r := mustRule(t, newSettings())
	got, err := followUp(context.Background(), &consenttest.Repo{Err: branch.ErrNoBase}, r, "", moduleName)
	if got != "" || !errors.Is(err, branch.ErrNoBase) || !strings.Contains(err.Error(), "the guard module compares with HEAD, but the repository has no commit") {
		t.Fatalf("followUp = %q, %v, want the missing HEAD error", got, err)
	}
}
