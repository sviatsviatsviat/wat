// Package consenttest holds what the tests of the guard modules share: a fake
// environment and repository, PreTool events, and assertions on the answers of
// a guard's hooks. Only tests import it.
package consenttest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// RepoRoot is the slash-separated path of the repository root that Env reports
// and the events of ToolEvent and Edit name. Pass it through Abs for the path
// of the platform.
const RepoRoot = "/repo"

// Abs returns the platform's absolute form of slash path p, adding the working
// directory's volume on Windows. It panics without one.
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
	return ToolEvent("Edit", map[string]any{"file_path": Abs(fmt.Sprintf("%s/%s", RepoRoot, path)), "old_string": oldText, "new_string": newText})
}

// AssertAsk runs the PreTool run and fails unless it asks with reason want,
// or, for an empty want, has no opinion.
func AssertAsk(t *testing.T, name string, run pretool.Run, event pretool.Event, want string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		got, err := run(context.Background(), Env{}, event)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if want == "" {
			if got != nil {
				t.Fatalf("result = %+v, want no opinion", got)
			}
			return
		}
		if got == nil || got.Reason != want {
			t.Fatalf("result = %+v, want an ask with %q", got, want)
		}
	})
}

// AssertBlocksOnce runs the Stop hook twice: the first must answer want and
// record wantState, the second must have no opinion.
func AssertBlocksOnce(t *testing.T, run stop.Run, event stop.Event, repo *Repo, module, want, wantState string) {
	t.Helper()
	got, err := run(context.Background(), Env{}, event)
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
	if got, err := run(context.Background(), Env{}, event); got != nil || err != nil {
		t.Fatalf("second stop = %+v, %v, want no opinion", got, err)
	}
}

// AssertQuiet fails unless the Stop hook newRun builds on the changes has no
// opinion and runs git exactly when wantGit.
func AssertQuiet(t *testing.T, name string, newRun func(func(string) consent.Repo) stop.Run, event stop.Event, changes []branch.Change, wantGit bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		repo := &Repo{State: t.TempDir(), Result: changes}
		run := newRun(func(string) consent.Repo { return repo })
		if got, err := run(context.Background(), Env{}, event); got != nil || err != nil {
			t.Fatalf("result = %+v, %v, want no opinion", got, err)
		}
		if (repo.Calls > 0) != wantGit {
			t.Fatalf("git ran %d times, want it to run: %v", repo.Calls, wantGit)
		}
	})
}

// AssertMissingBase fails unless the hook newRun builds returns
// branch.ErrNoBase when its base names no commit.
func AssertMissingBase(t *testing.T, newRun func(func(string) consent.Repo) stop.Run) {
	t.Helper()
	repo := &Repo{Err: branch.ErrNoBase}
	run := newRun(func(string) consent.Repo { return repo })
	got, err := run(context.Background(), Env{}, stop.Event{Turn: &model.TurnEnd{}})
	if got != nil || !errors.Is(err, branch.ErrNoBase) {
		t.Fatalf("result = %+v, error = %v, want ErrNoBase", got, err)
	}
}

// AssertHooks fails the test unless hooks are a PreTool hook followed by two
// more.
func AssertHooks(t *testing.T, hooks []common.Hook) {
	t.Helper()
	if len(hooks) != 3 {
		t.Fatalf("the module has %d hooks, want PreTool, Stop and SubagentStop", len(hooks))
	}
	if _, ok := hooktest.Unwrapped(hooks[0]).(pretool.Hook); !ok {
		t.Fatalf("the first hook is %T, want pretool.Hook", hooktest.Unwrapped(hooks[0]))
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
