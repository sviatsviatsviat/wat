package guard

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

const (
	repoRoot  = consenttest.RepoRoot
	watConfig = ".wat.json"
	filePath  = "file_path"
	content   = "content"
	cite      = `(AGENTS.md "Exemptions need the user's consent")`
	askTail   = ". Suppressing or weakening a check needs the user's consent."
	commitCmd = "git commit -m x"
	bash      = "Bash"
	commandIn = "command"
	readme    = "README.md"
	plainText = "text"
)

func noRepo(string) consent.Repo { panic("git must not run") }

func TestPreToolRun(t *testing.T) {
	current := func(_, rel string) (string, error) {
		if rel == watConfig {
			return "{\n  \"size\": {\n    \"enabled\": true,\n    \"exempt\": []\n  }\n}\n", nil
		}
		return "", nil
	}
	withCite := jsSettings()
	withCite.Cite = cite
	tests := []struct {
		name     string
		settings *hookSettings
		event    portable.PreToolEvent
		want     string
	}{
		{
			name: "an inline exemption", settings: jsSettings(),
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Guard: an inline check exemption in src/a.ts" + askTail,
		},
		{
			name: "the reason ends with the cite", settings: withCite,
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Guard: an inline check exemption in src/a.ts" + askTail + " " + cite,
		},
		{
			name: "a check switched off in wat's own config", settings: newSettings(),
			event: consenttest.Edit(watConfig, `"enabled": true`, `"enabled": false`),
			want:  `Guard: a weakening value in .wat.json: "enabled": false` + askTail,
		},
		{
			name: "a Write that drops the lines of a module file", settings: newSettings(),
			event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + watConfig), content: ""}),
			want:  `Guard: the change removes "{", "\"size\": {", "\"enabled\": true," from .wat.json` + askTail,
		},
		{name: "a harmless edit", settings: jsSettings(), event: consenttest.Edit("src/a.ts", "a();", "b();")},
		{name: "a Write that keeps the lines", settings: newSettings(), event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + watConfig), content: "{\n  \"size\": {\n    \"enabled\": true,\n    \"maxKib\": 1,\n    \"exempt\": []\n  }\n}\n"})},
		{name: "a shell command", settings: jsSettings(), event: consenttest.ToolEvent(bash, map[string]any{commandIn: "echo '// eslint-disable' >> src/a.ts"})},
		{name: "a file outside the repository", settings: jsSettings(), event: consenttest.ToolEvent("Edit", map[string]any{filePath: consenttest.Abs("/elsewhere/a.ts"), "old_string": "a", "new_string": "// eslint-disable"})},
		{name: "another tool", settings: jsSettings(), event: consenttest.ToolEvent("Read", map[string]any{filePath: consenttest.Abs(repoRoot + "/src/a.ts")})},
	}
	for _, tt := range tests {
		consenttest.AssertAsk(t, tt.name, preToolRun(tt.settings, current, noRepo), tt.event, tt.want)
	}
}

func TestPreToolRun_bashIsTheCommitGate(t *testing.T) {
	repo := &consenttest.Repo{Result: []branch.Change{{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true}}}
	run := preToolRun(jsSettings(), nil, func(string) consent.Repo { return repo })
	event := consenttest.ToolEvent(bash, map[string]any{commandIn: commitCmd})
	consenttest.AssertAsk(t, "a commit", run, event, "Guard: committing changes that need the user's consent: "+protectedReason+".")
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	write := consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/a.ts"), content: "x"})

	if _, err := preToolRun(jsSettings(), failing, noRepo)(context.Background(), consenttest.Env(), write); !errors.Is(err, boom) {
		t.Errorf("a file that cannot be read: error = %v, want %v", err, boom)
	}
	bad := newSettings()
	bad.Inline = []string{"("}
	if _, err := preToolRun(bad, failing, noRepo)(context.Background(), consenttest.Env(), write); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	empty := &hookSettings{}
	if got, err := preToolRun(empty, failing, noRepo)(context.Background(), consenttest.Env(), write); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}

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

func bashCall(command string) *portable.ToolCall {
	raw, err := json.Marshal(map[string]string{commandIn: command})
	if err != nil {
		panic(err)
	}
	return portable.NewToolCall(bash, raw, "")
}

func TestPostToolRun_informsOnceAndLeavesTheStopScanItsOwnReport(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true}}}
	s := jsSettings()
	s.Cite = cite
	newRepo := func(string) consent.Repo { return repo }
	run := postToolRun(s, newRepo)
	event := portable.PostToolEvent{Tool: bashCall("sed -i s/a/b/ .prettierignore")}

	got, err := run(context.Background(), consenttest.Env(), event)
	want := `Guard check: the work tree has uncommitted changes that need the user's consent:
- ` + protectedReason + `
Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. ` + cite
	if err != nil || got == nil || got.Message != want {
		t.Fatalf("post tool = %+v, %v, want the message\n%s", got, err, want)
	}
	if got, err := run(context.Background(), consenttest.Env(), event); got != nil || err != nil {
		t.Fatalf("post tool of the same content = %+v, %v, want no opinion", got, err)
	}
	stop, err := stopRun(s, newRepo)(context.Background(), consenttest.Env(), portable.StopEvent{Turn: &portable.TurnEnd{}})
	if err != nil || stop == nil || !strings.Contains(stop.FollowUp, "- "+protectedReason+"\n") {
		t.Fatalf("stop after the post tool report = %+v, %v, want it to block with the protected file", stop, err)
	}
}

func TestPostToolRun_noOpinion(t *testing.T) {
	changes := []branch.Change{{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true}}
	tests := []struct {
		name  string
		s     *hookSettings
		event portable.PostToolEvent
	}{
		{name: "a tool that is not a shell", s: jsSettings(), event: portable.PostToolEvent{Tool: portable.NewToolCall("Read", []byte(`{}`), "")}},
		{name: "an event without a tool call", s: jsSettings()},
		{name: "settings with nothing to look for", s: &hookSettings{}, event: portable.PostToolEvent{Tool: bashCall("ls")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &consenttest.Repo{State: t.TempDir(), Result: changes}
			run := postToolRun(tt.s, func(string) consent.Repo { return repo })
			if got, err := run(context.Background(), consenttest.Env(), tt.event); got != nil || err != nil {
				t.Fatalf("result = %+v, %v, want no opinion", got, err)
			}
			if repo.Calls != 0 {
				t.Fatalf("git ran %d times, want none", repo.Calls)
			}
		})
	}
}

func TestPostToolRun_failuresAreErrors(t *testing.T) {
	repo := &consenttest.Repo{Err: branch.ErrNoBase}
	event := portable.PostToolEvent{Tool: bashCall("ls")}
	got, err := postToolRun(newSettings(), func(string) consent.Repo { return repo })(context.Background(), consenttest.Env(), event)
	if got != nil || !errors.Is(err, branch.ErrNoBase) || !strings.Contains(err.Error(), "HEAD") {
		t.Fatalf("result = %+v, error = %v, want an error about HEAD", got, err)
	}
	bad := newSettings()
	bad.Inline = []string{"("}
	if _, err := postToolRun(bad, func(string) consent.Repo { return repo })(context.Background(), consenttest.Env(), event); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
}

func TestScanOf_missingHeadIsAnError(t *testing.T) {
	scan, err := scanOf(newSettings(), moduleName)
	if err != nil || scan == nil {
		t.Fatalf("scanOf = %+v, %v, want a scan", scan, err)
	}
	got, err := scan.FollowUp(context.Background(), &consenttest.Repo{Err: branch.ErrNoBase})
	if got != "" || !errors.Is(err, branch.ErrNoBase) || !strings.Contains(err.Error(), "the guard module compares with HEAD, but the repository has no commit") {
		t.Fatalf("FollowUp = %q, %v, want the missing HEAD error", got, err)
	}
}
