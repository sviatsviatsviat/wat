package consent

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// fakeEnv is a common.Env with a root and no settings.
type fakeEnv struct{ root string }

func (e fakeEnv) Root() string                                      { return e.root }
func (fakeEnv) Settings() any                                       { return nil }
func (fakeEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }

func TestStopRun(t *testing.T) {
	boom := errors.New("boom")
	scanOf := func(s *Scan, err error) func(common.Env) (*Scan, error) {
		return func(common.Env) (*Scan, error) { return s, err }
	}
	active := newScan("")
	tests := []struct {
		name    string
		event   stop.Event
		scan    func(common.Env) (*Scan, error)
		repo    *fakeRepo
		want    string
		wantErr error
		wantGit bool
	}{
		{
			name: "a finding blocks the stop", event: stop.Event{Turn: &model.TurnEnd{}},
			scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")},
			want: headerX + "\n- changed a\n" + followUpTail, wantGit: true,
		},
		{
			name: "a subagent stop blocks the same way", event: stop.Event{Subagent: &model.Subagent{}},
			scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")},
			want: headerX + "\n- changed a\n" + followUpTail, wantGit: true,
		},
		{name: "a stop that a hook already continued", event: stop.Event{Turn: &model.TurnEnd{StopHookActive: true}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a Cursor stop in a loop", event: stop.Event{Turn: &model.TurnEnd{LoopCount: 1}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a Cursor subagent stop in a loop", event: stop.Event{Subagent: &model.Subagent{LoopCount: 2}}, scan: scanOf(&active, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "a guard with nothing to look for", event: stop.Event{Turn: &model.TurnEnd{}}, scan: scanOf(nil, nil), repo: &fakeRepo{changes: changed("a")}},
		{name: "settings that fail", event: stop.Event{Turn: &model.TurnEnd{}}, scan: scanOf(nil, boom), repo: &fakeRepo{}, wantErr: boom},
		{name: "git that fails", event: stop.Event{Turn: &model.TurnEnd{}}, scan: scanOf(&active, nil), repo: &fakeRepo{changesErr: boom}, wantErr: boom, wantGit: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.repo.state = t.TempDir()
			var gotRoot string
			run := StopRun(func(root string) Repo { gotRoot = root; return tt.repo }, tt.scan)

			got, err := run(context.Background(), fakeEnv{root: "/r"}, tt.event)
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
