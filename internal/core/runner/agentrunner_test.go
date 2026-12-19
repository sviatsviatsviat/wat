package runner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const (
	launchRoot = "/launch"
	pingEvent  = "Ping"
)

func TestAgentRunner_Run_skipsAHookOfAnotherEvent(t *testing.T) {
	runner := New(2, nil, nil)
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), Call{
		Hooks: []hooks.Hook{{Target: hooks.Target{Event: "Other"}}}, Event: pingEvent,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestAgentRunner_Run_rootsHooksAtTheWorkTreeOfTheCwd(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name     string
		payload  string
		workTree func(context.Context, string) (string, error)
		wantRoot string
		wantExit int
		wantErr  string
	}{
		{name: "a cwd in a work tree", payload: `{"cwd":"/w/sub"}`, workTree: func(_ context.Context, dir string) (string, error) {
			if dir != "/w/sub" {
				t.Errorf("work tree asked about %q, want /w/sub", dir)
			}
			return "/w", nil
		}, wantRoot: "/w"},
		{name: "a cwd in no work tree", payload: `{"cwd":"/x"}`, workTree: func(context.Context, string) (string, error) { return "", nil }, wantRoot: launchRoot},
		{name: "no cwd", payload: `{}`, workTree: func(context.Context, string) (string, error) { return "", boom }, wantRoot: launchRoot},
		{name: "a payload that is no JSON", payload: "fix: a message\n", workTree: func(context.Context, string) (string, error) { return "", boom }, wantRoot: launchRoot},
		{name: "no work tree lookup", payload: `{"cwd":"/w"}`, wantRoot: launchRoot},
		{name: "a lookup that fails", payload: `{"cwd":"/w"}`, workTree: func(context.Context, string) (string, error) { return "", boom }, wantExit: 1, wantErr: "wat hook: work tree: boom\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := hooks.Target{Agent: "demo", Event: pingEvent}
			var gotRoot string
			run := New(2,
				map[hooks.Target]hooks.Decoder{target: func([]byte) (any, error) { return "ev", nil }},
				map[hooks.Target]hooks.Responder{target: {Fold: func(acc, _ any) (any, bool, error) { return acc, false, nil }}},
			)
			hook := hooks.Hook{Target: target, Run: func(_ context.Context, env hooks.Env, _ any) (any, error) {
				gotRoot = env.Root
				return nil, nil
			}}
			var stderr bytes.Buffer

			code := run(context.Background(), Call{
				Root: launchRoot, WorkTree: tt.workTree, Hooks: []hooks.Hook{hook}, Event: pingEvent,
				Stdin: strings.NewReader(tt.payload), Stdout: io.Discard, Stderr: &stderr,
			})

			if code != tt.wantExit || gotRoot != tt.wantRoot || stderr.String() != tt.wantErr {
				t.Fatalf("exit = %d, root = %q, stderr = %q, want %d, %q, %q", code, gotRoot, stderr.String(), tt.wantExit, tt.wantRoot, tt.wantErr)
			}
		})
	}
}

func TestAgentRunner_Run_givesHooksTheWorkTreeLookup(t *testing.T) {
	target := hooks.Target{Agent: "demo", Event: pingEvent}
	run := New(2,
		map[hooks.Target]hooks.Decoder{target: func([]byte) (any, error) { return "ev", nil }},
		map[hooks.Target]hooks.Responder{target: {Fold: func(acc, _ any) (any, bool, error) { return acc, false, nil }}},
	)
	var got string
	hook := hooks.Hook{Target: target, Run: func(ctx context.Context, env hooks.Env, _ any) (any, error) {
		var err error
		got, err = env.WorkTree(ctx, "/some/dir")
		return nil, err
	}}
	workTree := func(_ context.Context, dir string) (string, error) { return dir + "-top", nil }

	code := run(context.Background(), Call{
		Root: launchRoot, WorkTree: workTree, Hooks: []hooks.Hook{hook}, Event: pingEvent,
		Stdin: strings.NewReader(`{}`), Stdout: io.Discard, Stderr: io.Discard,
	})

	if code != 0 || got != "/some/dir-top" {
		t.Fatalf("exit = %d, lookup = %q, want 0 and /some/dir-top", code, got)
	}
}
