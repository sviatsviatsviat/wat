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
