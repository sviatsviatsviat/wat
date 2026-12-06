package exemptions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

const (
	repoRoot  = "/repo"
	filesTOML = ".wat/files.toml"
	filePath  = "file_path"
	content   = "content"
	cite      = `(AGENTS.md "Exemptions need the user's consent")`
	askTail   = ". Suppressing or weakening a check needs the user's consent."
)

// fakeEnv is a common.Env with a root and the given settings.
type fakeEnv struct{ settings any }

func (fakeEnv) Root() string                                        { return filepath.FromSlash(repoRoot) }
func (e fakeEnv) Settings() any                                     { return e.settings }
func (fakeEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }

// fakeRepo is a consent.Repo with canned changes, and a state directory.
type fakeRepo struct {
	changes []branch.Change
	state   string
	err     error
	calls   int
}

func (r *fakeRepo) Changes(context.Context, string) ([]branch.Change, error) {
	r.calls++
	return r.changes, r.err
}

func (r *fakeRepo) StateDir(context.Context) (string, error) { return r.state, nil }

// toolEvent returns a PreTool event for the native tool with the input.
func toolEvent(native string, input map[string]any) pretool.Event {
	raw, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	return pretool.Event{Tool: model.NewToolCall(native, raw, "")}
}

func edit(path, oldText, newText string) pretool.Event {
	return toolEvent("Edit", map[string]any{filePath: filepath.FromSlash(repoRoot + "/" + path), "old_string": oldText, "new_string": newText})
}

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
			event: edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Exemption guard: an inline check exemption in src/a.ts" + askTail,
		},
		{
			name: "the reason ends with the cite", settings: withCite,
			event: edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Exemption guard: an inline check exemption in src/a.ts" + askTail + " " + cite,
		},
		{
			name: "a check switched off in wat's own config", settings: NewSettings().(*settings),
			event: edit(filesTOML, "enabled = true", "enabled = false"),
			want:  "Exemption guard: a weakening value in .wat/files.toml: enabled = false" + askTail,
		},
		{
			name: "a Write that drops the lines of a module file", settings: NewSettings().(*settings),
			event: toolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/" + filesTOML), content: ""}),
			want:  `Exemption guard: the change removes "[checks.size]", "enabled = true" from .wat/files.toml` + askTail,
		},
		{name: "a harmless edit", settings: jsSettings(), event: edit("src/a.ts", "a();", "b();")},
		{name: "a Write that keeps the lines", settings: NewSettings().(*settings), event: toolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/" + filesTOML), content: "[checks.size]\nenabled = true\nmax-kib = 1\n"})},
		{name: "a shell command", settings: jsSettings(), event: toolEvent("Bash", map[string]any{"command": "echo '// eslint-disable' >> src/a.ts"})},
		{name: "a file outside the repository", settings: jsSettings(), event: toolEvent("Edit", map[string]any{filePath: filepath.FromSlash("/elsewhere/a.ts"), "old_string": "a", "new_string": "// eslint-disable"})},
		{name: "another tool", settings: jsSettings(), event: toolEvent("Read", map[string]any{filePath: filepath.FromSlash(repoRoot + "/src/a.ts")})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := preToolRun(current)(context.Background(), fakeEnv{tt.settings}, tt.event)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if tt.want == "" {
				if got != nil {
					t.Fatalf("result = %+v, want no opinion", got)
				}
				return
			}
			if got == nil || got.Decision != pretool.DecisionAsk || got.Reason != tt.want {
				t.Fatalf("result = %+v, want an ask with %q", got, tt.want)
			}
		})
	}
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	write := toolEvent("Write", map[string]any{filePath: filepath.FromSlash(repoRoot + "/a.ts"), content: "x"})

	if _, err := preToolRun(failing)(context.Background(), fakeEnv{jsSettings()}, write); !errors.Is(err, boom) {
		t.Errorf("a file that cannot be read: error = %v, want %v", err, boom)
	}
	if _, err := preToolRun(failing)(context.Background(), fakeEnv{"not settings"}, write); err == nil {
		t.Error("settings of another type: error = nil")
	}
	bad := NewSettings().(*settings)
	bad.Inline = []string{"("}
	if _, err := preToolRun(failing)(context.Background(), fakeEnv{bad}, write); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	empty := &settings{Base: mainBranch}
	if got, err := preToolRun(failing)(context.Background(), fakeEnv{empty}, write); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}

func TestStopRun_blocksOnceThenStaysQuiet(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir(), changes: []branch.Change{
		{Path: filesTOML, Old: enabledTrue, New: "enabled = false\n", OldExists: true, NewExists: true},
		{Path: "docs/a.md", New: "text\n", NewExists: true},
	}}
	s := NewSettings().(*settings)
	s.Cite = cite
	env := fakeEnv{s}
	newRepo := func(root string) consent.Repo {
		if root != env.Root() {
			t.Errorf("repository opened at %q, want %q", root, env.Root())
		}
		return repo
	}
	// The Stop and SubagentStop hooks run the same function.
	run := subagentstop.Run(stopRun(newRepo))
	event := stop.Event{Turn: &model.TurnEnd{}}

	got, err := run(context.Background(), env, event)
	if err != nil {
		t.Fatal(err)
	}
	want := "Exemption check: since main, this branch has changes that need the user's consent:\n" +
		"- a weakening value in .wat/files.toml: enabled = false\n" +
		"Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report. " + cite
	if got == nil || got.FollowUp != want {
		t.Fatalf("first stop = %+v, want the follow-up\n%s", got, want)
	}
	state, err := os.ReadFile(filepath.Join(repo.state, "wat", "exemptions-reported"))
	if err != nil || string(state) != "a weakening value in .wat/files.toml: enabled = false\n" {
		t.Fatalf("state file = %q, %v", state, err)
	}

	if got, err := run(context.Background(), env, event); got != nil || err != nil {
		t.Fatalf("second stop = %+v, %v, want no opinion", got, err)
	}

	repo.changes = append(repo.changes, branch.Change{Path: ".wat/docs.toml", Old: "x = 1\n", OldExists: true})
	got, err = run(context.Background(), env, event)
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
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{state: t.TempDir(), changes: changes}
			run := stopRun(func(string) consent.Repo { return repo })
			if got, err := run(context.Background(), fakeEnv{tt.s}, tt.event); got != nil || err != nil {
				t.Fatalf("result = %+v, %v, want no opinion", got, err)
			}
			if repo.calls != 0 {
				t.Fatalf("git ran %d times, want 0", repo.calls)
			}
		})
	}
}

func TestStopRun_missingBaseIsAnError(t *testing.T) {
	repo := &fakeRepo{err: branch.ErrNoBase}
	run := stopRun(func(string) consent.Repo { return repo })
	got, err := run(context.Background(), fakeEnv{NewSettings()}, stop.Event{Turn: &model.TurnEnd{}})
	if got != nil || !errors.Is(err, branch.ErrNoBase) {
		t.Fatalf("result = %+v, error = %v, want ErrNoBase", got, err)
	}
}

func TestHooks(t *testing.T) {
	hooks := Hooks()
	if len(hooks) != 3 {
		t.Fatalf("Hooks() has %d hooks, want PreTool, Stop and SubagentStop", len(hooks))
	}
	if _, ok := hooks[0].(pretool.Hook); !ok {
		t.Fatalf("the first hook is %T, want pretool.Hook", hooks[0])
	}
}
