package runner

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestAgentRunner_Run_skipsAHookOfAnotherEvent(t *testing.T) {
	runner := New(2, nil, nil)
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), Call{
		Hooks: []hooks.Hook{{Target: hooks.Target{Event: "Other"}}}, Event: "Ping",
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
