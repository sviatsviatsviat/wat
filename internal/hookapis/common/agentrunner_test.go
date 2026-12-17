package common_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestAgentRunner_Run_skipsAHookOfAnotherEvent(t *testing.T) {
	var r common.Registry
	r.Register("a", hooks.HookConfig{}, 2, nil, nil, nil)
	runner, _ := r.Runner("a")
	var stdout, stderr bytes.Buffer

	code := runner(context.Background(), common.HookCall{
		Hooks: []common.Hook{{Target: common.Target{Event: otherEventName}}}, Event: pingEventName,
		Stdin: strings.NewReader("{}"), Stdout: &stdout, Stderr: &stderr,
	})

	if code != 0 || stdout.Len() != 0 || stderr.String() != "wat hook: warning: no handlers for \"Ping\"\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
