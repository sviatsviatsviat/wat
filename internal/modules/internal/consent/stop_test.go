package consent

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestStopRun(t *testing.T) {
	boom := errors.New("boom")
	scanOf := func(s *Scan, err error) func() (*Scan, error) {
		return func() (*Scan, error) { return s, err }
	}
	active := newScan("")
	tests := []struct {
		name    string
		event   portable.StopEvent
		scan    func() (*Scan, error)
		repo    *fakeRepo
		want    string
		wantErr error
		wantGit bool
	}{
		{
			name: "a finding blocks the stop", event: portable.StopEvent{Turn: &portable.TurnEnd{}},
			scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")},
			want: headerX + "\n- changed a\n" + FollowUpTail, wantGit: true,
		},
		{
			name: "a subagent stop blocks the same way", event: portable.StopEvent{Subagent: &portable.Subagent{}},
			scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")},
			want: headerX + "\n- changed a\n" + FollowUpTail, wantGit: true,
		},
		{name: "a stop that a hook already continued", event: portable.StopEvent{Turn: &portable.TurnEnd{StopHookActive: true}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a Cursor stop in a loop", event: portable.StopEvent{Turn: &portable.TurnEnd{LoopCount: 1}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a Cursor subagent stop in a loop", event: portable.StopEvent{Subagent: &portable.Subagent{LoopCount: 2}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a guard with nothing to look for", event: portable.StopEvent{Turn: &portable.TurnEnd{}}, scan: scanOf(nil, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a rule that fails", event: portable.StopEvent{Turn: &portable.TurnEnd{}}, scan: scanOf(nil, boom), repo: &fakeRepo{}, wantErr: boom},
		{name: "git that fails", event: portable.StopEvent{Turn: &portable.TurnEnd{}}, scan: scanOf(&active, nil), repo: &fakeRepo{changesErr: boom}, wantErr: boom, wantGit: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.repo.state = t.TempDir()
			var gotRoot string
			run := StopRun(func(root string) Repo { gotRoot = root; return tt.repo }, tt.scan)

			got, err := run(context.Background(), hooks.Env{Root: "/r"}, tt.event)
			if !errors.Is(err, tt.wantErr) || (err == nil) != (tt.wantErr == nil) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if (got != nil) != (tt.want != "") || (got != nil && got.FollowUp != tt.want) {
				t.Fatalf("result = %+v, want follow-up %q", got, tt.want)
			}
			if (gotRoot != "") != tt.wantGit || (tt.wantGit && gotRoot != "/r") {
				t.Fatalf("repo opened at %q, want opened at the root = %v", gotRoot, tt.wantGit)
			}
		})
	}
}
