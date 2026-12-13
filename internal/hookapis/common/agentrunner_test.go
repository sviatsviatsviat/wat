package common

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestAgentRunner_Run_responsesThatCannotBeMerged(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "a", Manifest: adoptingManifest{unmergeableHook{}}}, 2, nil)
	runner, _ := r.Runner("a")
	var stdout, stderr bytes.Buffer

	code := runner.Run(context.Background(), HookCall{
		Hooks: []Hook{stubHook{}, stubHook{}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 1 || stdout.Len() != 0 || stderr.String() != "wat hook: merge: boom\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestAgentRunner_Run_skipsAHookItsAgentDoesNotAdopt(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "a", Manifest: adoptingManifest{}}, 2, nil)
	runner, _ := r.Runner("a")
	var stdout, stderr bytes.Buffer

	code := runner.Run(context.Background(), HookCall{
		Hooks: []Hook{stubHook{}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
