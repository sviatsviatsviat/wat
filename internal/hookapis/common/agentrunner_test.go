package common

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func testRunner() Runner {
	var r Registry
	r.Register("a", nil, hooks.HookConfig{}, 2, nil)
	runner, _ := r.Runner("a")
	return runner
}

func TestAgentRunner_Run_responsesThatCannotBeMerged(t *testing.T) {
	responses := []pingOutput{mapOutput{}, &textOutput{}}
	ping := NewHook(func(context.Context, Env, pingEvent) (pingOutput, error) {
		next := responses[0]
		responses = responses[1:]
		return next, nil
	})
	runner := testRunner()
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), HookCall{
		Hooks: []Hook{ping, ping}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 1 || stdout.Len() != 0 || stderr.String() != "wat hook: merge: cannot merge *common.textOutput\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestAgentRunner_Run_skipsAHookOfAnotherEvent(t *testing.T) {
	runner := testRunner()
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), HookCall{
		Hooks: []Hook{{Target: Target{Event: otherEventName}}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
