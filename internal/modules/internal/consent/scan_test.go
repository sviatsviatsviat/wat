package consent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

const (
	moduleX = "guardx"
	headerX = "Check: since main:"
	noBase  = "the guardx guard has no main"
)

func findingsOf(changes []branch.Change) []Finding {
	var out []Finding
	for _, c := range changes {
		text := "changed " + c.Path
		out = append(out, Finding{Text: text, Key: text})
	}
	return out
}

func newScan(cite string) Scan {
	return Scan{Record: moduleX, Header: headerX, Base: "main", NoBase: noBase, Cite: cite, Findings: findingsOf}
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

func TestScan_FollowUp_withoutFindingsRunsNoMoreGit(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir()}
	if got, err := newScan("").FollowUp(context.Background(), repo); err != nil || got != "" {
		t.Fatalf("FollowUp = %q, %v, want nothing", got, err)
	}
	if repo.stateCalls != 0 {
		t.Fatalf("StateDir was called %d times, want 0", repo.stateCalls)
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
			wantErr: noBase + ": ",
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

func TestScan_FollowUp_reportsAKeyAndNotItsText(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir(), changes: changed("a")}
	ctx := context.Background()
	scan := newScan("")
	// The text is the same for every version of the change; only the key differs.
	version := "1"
	scan.Findings = func([]branch.Change) []Finding {
		return []Finding{{Text: "changed a", Key: "a " + version}}
	}

	want := headerX + "\n- changed a\n" + followUpTail
	if got, err := scan.FollowUp(ctx, repo); err != nil || got != want {
		t.Fatalf("first FollowUp = %q, %v, want %q", got, err, want)
	}
	if got, err := scan.FollowUp(ctx, repo); err != nil || got != "" {
		t.Fatalf("FollowUp of the same key = %q, %v, want nothing", got, err)
	}
	version = "2"
	if got, err := scan.FollowUp(ctx, repo); err != nil || got != want {
		t.Fatalf("FollowUp of a new key = %q, %v, want %q", got, err, want)
	}
	state, err := os.ReadFile(filepath.Join(repo.state, "wat", moduleX+"-reported"))
	if err != nil || string(state) != "a 2\n" {
		t.Fatalf("state file = %q, %v, want the keys, not the texts", state, err)
	}
}

func TestReported(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir()}
	ctx := context.Background()

	got, err := readReported(ctx, repo, moduleX)
	if err != nil || len(got) != 0 {
		t.Fatalf("readReported before a write = %v, %v, want none", got, err)
	}
	if err := writeReported(ctx, repo, moduleX, []string{"a 1", "b"}); err != nil {
		t.Fatal(err)
	}
	state, err := os.ReadFile(filepath.Join(repo.state, "wat", moduleX+"-reported"))
	if err != nil || string(state) != "a 1\nb\n" {
		t.Fatalf("state file = %q, %v, want one key per line", state, err)
	}
	got, err = readReported(ctx, repo, moduleX)
	if want := map[string]bool{"a 1": true, "b": true}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("readReported = %v, %v, want %v", got, err, want)
	}
	if err := writeReported(ctx, repo, moduleX, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	got, _ = readReported(ctx, repo, moduleX)
	if want := map[string]bool{"c": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("readReported after a second write = %v, want %v", got, want)
	}
}

func TestReported_errors(t *testing.T) {
	boom := errors.New("boom")
	ctx := context.Background()
	if _, err := readReported(ctx, &fakeRepo{stateErr: boom}, moduleX); !errors.Is(err, boom) {
		t.Errorf("readReported with an unknown state directory: error = %v, want %v", err, boom)
	}
	if err := writeReported(ctx, &fakeRepo{stateErr: boom}, moduleX, nil); !errors.Is(err, boom) {
		t.Errorf("writeReported with an unknown state directory: error = %v, want %v", err, boom)
	}
}
