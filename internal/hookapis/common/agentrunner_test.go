package common

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func adaptedRunner(native Hook) Runner {
	var r Registry
	r.Register("a", stubAdapter(native), hooks.HookConfig{}, 2, nil)
	runner, _ := r.Runner("a")
	return runner
}

func TestAgentRunner_Run_responsesThatCannotBeMerged(t *testing.T) {
	responses := []pingOutput{mapOutput{}, &textOutput{}}
	ping := ResultHook[pingEvent, pingOutput]{Run: func(context.Context, Env, pingEvent) (pingOutput, error) {
		next := responses[0]
		responses = responses[1:]
		return next, nil
	}}
	runner := adaptedRunner(ping)
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), HookCall{
		Hooks: []Hook{stubHook{}, stubHook{}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 1 || stdout.Len() != 0 || stderr.String() != "wat hook: merge: cannot merge *common.textOutput\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestAgentRunner_Run_skipsAHookItsAgentDoesNotAdapt(t *testing.T) {
	runner := adaptedRunner(nil)
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), HookCall{
		Hooks: []Hook{stubHook{}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
