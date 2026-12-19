package consent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

const (
	moduleX = "guardx"
	headerX = "Check: since main:"
)

func findingsOf(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		out = append(out, "changed "+c.Path)
	}
	return out
}

func newScan(cite string) Scan {
	return Scan{Module: moduleX, Header: headerX, Base: "main", Cite: cite, Findings: findingsOf}
}

func changed(paths ...string) []branch.Change {
	var out []branch.Change
	for _, p := range paths {
		out = append(out, branch.Change{Path: p})
	}
	return out
}

func TestScan_FollowUp_reportsEachFindingOnce(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir(), changes: changed("a", "b", "a")}
	ctx := context.Background()

	got, err := newScan("(rule)").FollowUp(ctx, repo)
	want := headerX + "\n- changed a\n- changed b\n" + followUpTail + " (rule)"
	if err != nil || got != want {
		t.Fatalf("first FollowUp = %q, %v, want %q", got, err, want)
	}
	state, err := os.ReadFile(filepath.Join(repo.state, "wat", moduleX+"-reported"))
	if err != nil || string(state) != "changed a\nchanged b\n" {
		t.Fatalf("state file = %q, %v", state, err)
	}

	if got, err := newScan("").FollowUp(ctx, repo); err != nil || got != "" {
		t.Fatalf("second FollowUp = %q, %v, want nothing", got, err)
	}

	repo.changes = changed("a", "c")
	got, err = newScan("").FollowUp(ctx, repo)
	want = headerX + "\n- changed c\n" + followUpTail
	if err != nil || got != want {
		t.Fatalf("third FollowUp = %q, %v, want %q", got, err, want)
	}
	state, _ = os.ReadFile(filepath.Join(repo.state, "wat", moduleX+"-reported"))
	if string(state) != "changed a\nchanged c\n" {
		t.Fatalf("state file after the third = %q, want the current findings only", state)
	}
}

func TestScan_FollowUp_reportsAgainAfterAScanWithoutFindings(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir(), changes: changed("a")}
	ctx := context.Background()
	want := headerX + "\n- changed a\n" + followUpTail

	if got, err := newScan("").FollowUp(ctx, repo); err != nil || got != want {
		t.Fatalf("first FollowUp = %q, %v, want %q", got, err, want)
	}
	repo.changes = nil
	if got, err := newScan("").FollowUp(ctx, repo); err != nil || got != "" {
		t.Fatalf("clean FollowUp = %q, %v, want nothing", got, err)
	}
	repo.changes = changed("a")
	if got, err := newScan("").FollowUp(ctx, repo); err != nil || got != want {
		t.Fatalf("FollowUp after a clean scan = %q, %v, want %q", got, err, want)
	}
}

func TestScan_FollowUp_withoutFindingsWritesNothing(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir()}
	if got, err := newScan("").FollowUp(context.Background(), repo); err != nil || got != "" {
		t.Fatalf("FollowUp = %q, %v, want nothing", got, err)
	}
	if _, err := os.Stat(filepath.Join(repo.state, "wat")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a state directory was written: %v", err)
	}
}

func TestScan_FollowUp_errors(t *testing.T) {
	boom := errors.New("boom")
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		repo    *fakeRepo
		wantErr string
		wantIs  error
	}{
		{name: "git fails", repo: &fakeRepo{changesErr: boom}, wantIs: boom},
		{
			name:    "the base is missing",
			repo:    &fakeRepo{changesErr: branch.ErrNoBase},
			wantErr: `compares with the branch "main", which does not exist; set hooks.base of the guardx module in .wat.json`,
			wantIs:  branch.ErrNoBase,
		},
		{name: "the state directory is unknown", repo: &fakeRepo{changes: changed("a"), stateErr: boom}, wantIs: boom},
		{name: "the state file cannot be written", repo: &fakeRepo{changes: changed("a"), state: blocked}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newScan("").FollowUp(context.Background(), tt.repo)
			if err == nil || got != "" {
				t.Fatalf("FollowUp = %q, %v, want an error and no follow-up", got, err)
			}
			if tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want it to contain %q", err, tt.wantErr)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("error = %v, want it to wrap %v", err, tt.wantIs)
			}
		})
	}
}
