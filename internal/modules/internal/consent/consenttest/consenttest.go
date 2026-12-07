// Package consenttest holds what the tests of the guard modules share: a fake
// environment and repository, PreTool events, and assertions on the answers of
// a guard's hooks. Only tests import it.
package consenttest

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// RepoRoot is the slash-separated path of the repository root that Env reports
// and the events of ToolEvent and Edit name. Pass it through Abs for the path
// of the platform.
const RepoRoot = "/repo"

// Abs returns the absolute path of the slash-separated path p in the form of
// the platform. A path that starts with a slash has no volume on Windows, which
// takes the one of the working directory, so only Abs makes it a path that the
// guards treat as absolute. It panics when the working directory is unknown.
func Abs(p string) string {
	a, err := filepath.Abs(filepath.FromSlash(p))
	if err != nil {
		panic(err)
	}
	return a
}

// ToolEvent returns a PreTool event for the native tool with the input. It
// panics when the input cannot be encoded as JSON.
func ToolEvent(native string, input map[string]any) pretool.Event {
	raw, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	return pretool.Event{Tool: model.NewToolCall(native, raw, "")}
}

// Edit returns the PreTool event of an Edit of the file at the slash-separated
// path below RepoRoot that replaces oldText with newText.
func Edit(path, oldText, newText string) pretool.Event {
	return ToolEvent("Edit", map[string]any{"file_path": Abs(RepoRoot + "/" + path), "old_string": oldText, "new_string": newText})
}

// AssertAsk runs the PreTool run for the settings and event as the subtest
// name, and fails it unless the answer is an ask with the reason want, or, for
// an empty want, no opinion. An error fails it.
func AssertAsk(t *testing.T, name string, run pretool.Run, settings any, event pretool.Event, want string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		got, err := run(context.Background(), Env{Value: settings}, event)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if want == "" {
			if got != nil {
				t.Fatalf("result = %+v, want no opinion", got)
			}
			return
		}
		if got == nil || got.Decision != pretool.DecisionAsk || got.Reason != want {
			t.Fatalf("result = %+v, want an ask with %q", got, want)
		}
	})
}

// AssertBlocksOnce runs the Stop hook for event twice and fails the test unless
// the first run answers with the follow-up want and records wantState in the
// module's state file below repo.State, and the second has no opinion.
func AssertBlocksOnce(t *testing.T, run stop.Run, env Env, event stop.Event, repo *Repo, module, want, wantState string) {
	t.Helper()
	got, err := run(context.Background(), env, event)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.FollowUp != want {
		t.Fatalf("first stop = %+v, want the follow-up\n%s", got, want)
	}
	dir, err := os.OpenRoot(repo.State)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	state, err := dir.ReadFile(filepath.Join("wat", module+"-reported"))
	if err != nil || string(state) != wantState {
		t.Fatalf("state file = %q, %v, want %q", state, err, wantState)
	}
	if got, err := run(context.Background(), env, event); got != nil || err != nil {
		t.Fatalf("second stop = %+v, %v, want no opinion", got, err)
	}
}

// AssertQuiet runs, as the subtest name, the Stop hook that newRun builds on a
// repository with the changes, for the settings and event. It fails the
// subtest unless the hook has no opinion and runs git exactly when wantGit is
// true. newRun is a guard's stopRun.
func AssertQuiet(t *testing.T, name string, newRun func(func(string) consent.Repo) stop.Run, settings any, event stop.Event, changes []branch.Change, wantGit bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		repo := &Repo{State: t.TempDir(), Result: changes}
		run := newRun(func(string) consent.Repo { return repo })
		if got, err := run(context.Background(), Env{Value: settings}, event); got != nil || err != nil {
			t.Fatalf("result = %+v, %v, want no opinion", got, err)
		}
		if (repo.Calls > 0) != wantGit {
			t.Fatalf("git ran %d times, want it to run: %v", repo.Calls, wantGit)
		}
	})
}

// AssertMissingBase fails the test unless the Stop hook that newRun builds, for
// the settings, fails with an error that wraps branch.ErrNoBase when its base
// names no commit. newRun is a guard's stopRun.
func AssertMissingBase(t *testing.T, newRun func(func(string) consent.Repo) stop.Run, settings any) {
	t.Helper()
	repo := &Repo{Err: branch.ErrNoBase}
	run := newRun(func(string) consent.Repo { return repo })
	got, err := run(context.Background(), Env{Value: settings}, stop.Event{Turn: &model.TurnEnd{}})
	if got != nil || !errors.Is(err, branch.ErrNoBase) {
		t.Fatalf("result = %+v, error = %v, want ErrNoBase", got, err)
	}
}

// AssertHooks fails the test unless hooks are a PreTool hook followed by two
// more.
func AssertHooks(t *testing.T, hooks []common.Hook) {
	t.Helper()
	if len(hooks) != 3 {
		t.Fatalf("Hooks() has %d hooks, want PreTool, Stop and SubagentStop", len(hooks))
	}
	if _, ok := hooks[0].(pretool.Hook); !ok {
		t.Fatalf("the first hook is %T, want pretool.Hook", hooks[0])
	}
}

// AssertValidate checks, as the subtest name, that err is nil for an empty
// wantErr, and otherwise contains every text of wantErr.
func AssertValidate(t *testing.T, name string, err error, wantErr []string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if len(wantErr) == 0 {
			if err != nil {
				t.Fatalf("Validate = %v, want nil", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("Validate = nil, want %q", wantErr)
		}
		for _, want := range wantErr {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Validate = %v, want it to contain %q", err, want)
			}
		}
	})
}
