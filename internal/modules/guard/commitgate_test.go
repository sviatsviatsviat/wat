package guard

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestIsGitCommit(t *testing.T) {
	tests := []struct {
		command string
		want    bool
	}{
		{command: "git commit", want: true},
		{command: "git commit -m 'a message'", want: true},
		{command: "git add . && git commit -m x", want: true},
		{command: "cd sub; git commit --amend", want: true},
		{command: "git -C sub commit", want: true},
		{command: "git -c user.name=a commit", want: true},
		{command: "git --no-pager commit", want: true},
		{command: "/usr/bin/git commit", want: true},
		{command: "git.exe commit", want: true},
		{command: "git status"},
		{command: "git log --grep commit"},
		{command: "git -C commit status"},
		{command: "git"},
		{command: "git -C"},
		{command: "gitk commit"},
		{command: "echo commit"},
		{command: `sh -c "git commit -m x"`},
		{command: `echo "then git commit now"`, want: true},
		{command: ""},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			if got := isGitCommit(tt.command); got != tt.want {
				t.Fatalf("isGitCommit(%q) = %v, want %v", tt.command, got, tt.want)
			}
		})
	}
}

func TestCommitGate(t *testing.T) {
	protected := branch.Change{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true}
	harmless := branch.Change{Path: readme, New: plainText, NewExists: true}
	withCite := jsSettings()
	withCite.Cite = cite
	tests := []struct {
		name     string
		settings *hookSettings
		changes  []branch.Change
		command  string
		want     string
		wantGit  bool
	}{
		{
			name: "a commit with a protected file changed", settings: jsSettings(), changes: []branch.Change{protected, harmless}, command: commitCmd,
			want: "Guard: committing changes that need the user's consent: " + protectedReason + ".", wantGit: true,
		},
		{
			name: "a commit lists every finding and ends with the cite", settings: withCite,
			changes: []branch.Change{protected, {Path: srcFile, New: eslintDisable, NewExists: true}},
			command: "git add . && git commit -m x",
			want:    "Guard: committing changes that need the user's consent: " + protectedReason + "; an inline check exemption in src/a.ts. " + cite, wantGit: true,
		},
		{name: "a commit with nothing to object to", settings: jsSettings(), changes: []branch.Change{harmless}, command: commitCmd, wantGit: true},
		{name: "another git command", settings: jsSettings(), changes: []branch.Change{protected}, command: "git status"},
		{name: "another command", settings: jsSettings(), changes: []branch.Change{protected}, command: "go test ./..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &consenttest.Repo{Result: tt.changes}
			newRepo := func(root string) consent.Repo {
				if root != consenttest.Abs(repoRoot) {
					t.Errorf("repository opened at %q, want %q", root, consenttest.Abs(repoRoot))
				}
				return repo
			}
			// A denied commit asks again: the gate records nothing.
			for _, attempt := range []string{"first", "again"} {
				got, err := commitGate(context.Background(), consenttest.Env(), mustRule(t, tt.settings), tt.settings.Cite, newRepo, tt.command)
				if err != nil || (got == nil) != (tt.want == "") || (got != nil && got.Reason != tt.want) {
					t.Fatalf("%s: result = %+v, error = %v, want an ask with %q", attempt, got, err, tt.want)
				}
			}
			if (repo.Calls > 0) != tt.wantGit {
				t.Fatalf("git ran %d times, want it to run: %v", repo.Calls, tt.wantGit)
			}
		})
	}
}

func TestCommitGate_gitFails(t *testing.T) {
	repo := &consenttest.Repo{Err: branch.ErrNoBase}
	got, err := commitGate(context.Background(), consenttest.Env(), mustRule(t, jsSettings()), "", func(string) consent.Repo { return repo }, commitCmd)
	if got != nil || !errors.Is(err, branch.ErrNoBase) {
		t.Fatalf("result = %+v, error = %v, want ErrNoBase", got, err)
	}
}
