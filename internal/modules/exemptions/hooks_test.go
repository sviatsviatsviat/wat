package exemptions

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

const (
	repoRoot  = consenttest.RepoRoot
	filesTOML = ".wat/files.toml"
	filePath  = "file_path"
	content   = "content"
	cite      = `(AGENTS.md "Exemptions need the user's consent")`
	askTail   = ". Suppressing or weakening a check needs the user's consent."
)

func TestPreToolRun(t *testing.T) {
	current := func(_, rel string) (string, error) {
		if rel == filesTOML {
			return "[checks.size]\nenabled = true\n", nil
		}
		return "", nil
	}
	withCite := jsSettings()
	withCite.Cite = cite
	tests := []struct {
		name     string
		settings *settings
		event    pretool.Event
		want     string
	}{
		{
			name: "an inline exemption", settings: jsSettings(),
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Exemption guard: an inline check exemption in src/a.ts" + askTail,
		},
		{
			name: "the reason ends with the cite", settings: withCite,
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Exemption guard: an inline check exemption in src/a.ts" + askTail + " " + cite,
		},
		{
			name: "a check switched off in wat's own config", settings: NewSettings().(*settings),
			event: consenttest.Edit(filesTOML, "enabled = true", "enabled = false"),
			want:  "Exemption guard: a weakening value in .wat/files.toml: enabled = false" + askTail,
		},
		{
			name: "a Write that drops the lines of a module file", settings: NewSettings().(*settings),
			event: consenttest.ToolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/" + filesTOML), content: ""}),
			want:  `Exemption guard: the change removes "[checks.size]", "enabled = true" from .wat/files.toml` + askTail,
		},
		{name: "a harmless edit", settings: jsSettings(), event: consenttest.Edit("src/a.ts", "a();", "b();")},
		{name: "a Write that keeps the lines", settings: NewSettings().(*settings), event: consenttest.ToolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/" + filesTOML), content: "[checks.size]\nenabled = true\nmax-kib = 1\n"})},
		{name: "a shell command", settings: jsSettings(), event: consenttest.ToolEvent("Bash", map[string]any{"command": "echo '// eslint-disable' >> src/a.ts"})},
		{name: "a file outside the repository", settings: jsSettings(), event: consenttest.ToolEvent("Edit", map[string]any{filePath: filepath.FromSlash("/elsewhere/a.ts"), "old_string": "a", "new_string": "// eslint-disable"})},
		{name: "another tool", settings: jsSettings(), event: consenttest.ToolEvent("Read", map[string]any{filePath: filepath.FromSlash(repoRoot + "/src/a.ts")})},
	}
	for _, tt := range tests {
		consenttest.AssertAsk(t, tt.name, preToolRun(current), tt.settings, tt.event, tt.want)
	}
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	write := consenttest.ToolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/a.ts"), content: "x"})

	if _, err := preToolRun(failing)(context.Background(), consenttest.Env{Value: jsSettings()}, write); !errors.Is(err, boom) {
		t.Errorf("a file that cannot be read: error = %v, want %v", err, boom)
	}
	if _, err := preToolRun(failing)(context.Background(), consenttest.Env{Value: "not settings"}, write); err == nil {
		t.Error("settings of another type: error = nil")
	}
	bad := NewSettings().(*settings)
	bad.Inline = []string{"("}
	if _, err := preToolRun(failing)(context.Background(), consenttest.Env{Value: bad}, write); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	empty := &settings{Base: mainBranch}
	if got, err := preToolRun(failing)(context.Background(), consenttest.Env{Value: empty}, write); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}

func TestStopRun_blocksOnceThenStaysQuiet(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{
		{Path: filesTOML, Old: enabledTrue, New: "enabled = false\n", OldExists: true, NewExists: true},
		{Path: "docs/a.md", New: "text\n", NewExists: true},
	}}
	s := NewSettings().(*settings)
	s.Cite = cite
	env := consenttest.Env{Value: s}
	newRepo := func(root string) consent.Repo {
		if root != env.Root() {
			t.Errorf("repository opened at %q, want %q", root, env.Root())
		}
		return repo
	}
	// The Stop and SubagentStop hooks run the same function.
	run := subagentstop.Run(stopRun(newRepo))
	event := stop.Event{Turn: &model.TurnEnd{}}

	want := "Exemption check: since main, this branch has changes that need the user's consent:\n" +
		"- a weakening value in .wat/files.toml: enabled = false\n" +
		"Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. " + cite
	consenttest.AssertBlocksOnce(t, run, env, event, repo, moduleName, want, "a weakening value in .wat/files.toml: enabled = false\n")

	repo.Result = append(repo.Result, branch.Change{Path: ".wat/docs.toml", Old: "x = 1\n", OldExists: true})
	got, err := run(context.Background(), env, event)
	if err != nil || got == nil || !strings.Contains(got.FollowUp, `- the change removes "x = 1" from .wat/docs.toml`) || strings.Contains(got.FollowUp, "enabled = false") {
		t.Fatalf("stop with a new finding = %+v, %v, want only the new finding", got, err)
	}
}

func TestStopRun_noOpinion(t *testing.T) {
	changes := []branch.Change{{Path: filesTOML, Old: enabledTrue, New: "enabled = false\n"}}
	tests := []struct {
		name  string
		s     *settings
		event stop.Event
	}{
		{name: "a stop that a hook already continued", s: NewSettings().(*settings), event: stop.Event{Turn: &model.TurnEnd{StopHookActive: true}}},
		{name: "a stop in a Cursor loop", s: NewSettings().(*settings), event: stop.Event{Turn: &model.TurnEnd{LoopCount: 1}}},
		{name: "settings with nothing to look for", s: &settings{Base: mainBranch}, event: stop.Event{Turn: &model.TurnEnd{}}},
	}
	for _, tt := range tests {
		consenttest.AssertQuiet(t, tt.name, stopRun, tt.s, tt.event, changes, false)
	}
}

func TestStopRun_missingBaseIsAnError(t *testing.T) {
	consenttest.AssertMissingBase(t, stopRun, NewSettings())
}

func TestHooks(t *testing.T) {
	consenttest.AssertHooks(t, Hooks())
}
