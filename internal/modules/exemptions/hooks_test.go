package exemptions

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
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
			name: "a check switched off in wat's own config", settings: settingtest.New[settings](),
			event: consenttest.Edit(filesTOML, "enabled = true", "enabled = false"),
			want:  "Exemption guard: a weakening value in .wat/files.toml: enabled = false" + askTail,
		},
		{
			name: "a Write that drops the lines of a module file", settings: settingtest.New[settings](),
			event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + filesTOML), content: ""}),
			want:  `Exemption guard: the change removes "[checks.size]", "enabled = true" from .wat/files.toml` + askTail,
		},
		{name: "a harmless edit", settings: jsSettings(), event: consenttest.Edit("src/a.ts", "a();", "b();")},
		{name: "a Write that keeps the lines", settings: settingtest.New[settings](), event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + filesTOML), content: "[checks.size]\nenabled = true\nmax-kib = 1\n"})},
		{name: "a shell command", settings: jsSettings(), event: consenttest.ToolEvent("Bash", map[string]any{"command": "echo '// eslint-disable' >> src/a.ts"})},
		{name: "a file outside the repository", settings: jsSettings(), event: consenttest.ToolEvent("Edit", map[string]any{filePath: consenttest.Abs("/elsewhere/a.ts"), "old_string": "a", "new_string": "// eslint-disable"})},
		{name: "another tool", settings: jsSettings(), event: consenttest.ToolEvent("Read", map[string]any{filePath: consenttest.Abs(repoRoot + "/src/a.ts")})},
	}
	for _, tt := range tests {
		consenttest.AssertAsk(t, tt.name, preToolRun(tt.settings, current), tt.event, tt.want)
	}
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	write := consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/a.ts"), content: "x"})

	if _, err := preToolRun(jsSettings(), failing)(context.Background(), consenttest.Env{}, write); !errors.Is(err, boom) {
		t.Errorf("a file that cannot be read: error = %v, want %v", err, boom)
	}
	bad := settingtest.New[settings]()
	bad.Inline = []string{"("}
	if _, err := preToolRun(bad, failing)(context.Background(), consenttest.Env{}, write); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	empty := &settings{Base: mainBranch}
	if got, err := preToolRun(empty, failing)(context.Background(), consenttest.Env{}, write); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}

func TestStopRun_blocksOnceThenStaysQuiet(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{
		{Path: filesTOML, Old: enabledTrue, New: "enabled = false\n", OldExists: true, NewExists: true},
		{Path: "docs/a.md", New: "text\n", NewExists: true},
	}}
	s := settingtest.New[settings]()
	s.Cite = cite
	env := consenttest.Env{}
	newRepo := func(root string) consent.Repo {
		if root != env.Root() {
			t.Errorf("repository opened at %q, want %q", root, env.Root())
		}
		return repo
	}
	// The Stop and SubagentStop hooks run the same function.
	run := subagentstop.Run(stopRun(s, newRepo))
	event := stop.Event{Turn: &model.TurnEnd{}}

	want := `Exemption check: since main, this branch has changes that need the user's consent:
- a weakening value in .wat/files.toml: enabled = false
Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. ` + cite
	consenttest.AssertBlocksOnce(t, run, event, repo, moduleName, want, "a weakening value in .wat/files.toml: enabled = false\n")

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
		{name: "a stop that a hook already continued", s: settingtest.New[settings](), event: stop.Event{Turn: &model.TurnEnd{StopHookActive: true}}},
		{name: "a stop in a Cursor loop", s: settingtest.New[settings](), event: stop.Event{Turn: &model.TurnEnd{LoopCount: 1}}},
		{name: "settings with nothing to look for", s: &settings{Base: mainBranch}, event: stop.Event{Turn: &model.TurnEnd{}}},
	}
	for _, tt := range tests {
		newRun := func(newRepo func(string) consent.Repo) stop.Run { return stopRun(tt.s, newRepo) }
		consenttest.AssertQuiet(t, tt.name, newRun, tt.event, changes, false)
	}
}

func TestStopRun_missingBaseIsAnError(t *testing.T) {
	consenttest.AssertMissingBase(t, func(newRepo func(string) consent.Repo) stop.Run {
		return stopRun(settingtest.New[settings](), newRepo)
	})
}

func TestRegister(t *testing.T) {
	src := &settingtest.Source{Tables: map[string]setting.Table{"hooks": {keyCode: []any{srcFile}, keyInline: []any{"@ts-ignore"}}}}
	r := hooktest.Registered(t, Register, settingtest.Store{moduleName: src}, moduleName)
	if len(r.Checks()) != 0 || len(src.Errs) != 0 {
		t.Fatalf("checks = %+v with errors %v, want no checks", r.Checks(), src.Errs)
	}
	hooks := r.Hooks()
	consenttest.AssertHooks(t, hooks)
	// The PreTool hook guards with the patterns its table set.
	run := hooktest.Unwrapped(hooks[0]).(pretool.Hook).Run
	consenttest.AssertAsk(t, "the configured pattern", run, consenttest.Edit(srcFile, "a();", "// @ts-ignore\na();"), "Exemption guard: an inline check exemption in src/a.ts"+askTail)
}
