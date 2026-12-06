package consent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// Repo is the git access a Scan needs. Git returns the implementation that
// runs git.
type Repo interface {
	// Changes returns the files the branch changed since it left base, as
	// branch.Git.Changes does, including its error for a base that names no
	// commit.
	Changes(ctx context.Context, base string) ([]branch.Change, error)
	// StateDir returns the absolute path of the directory, private to the
	// working tree, where the scan keeps what it reported.
	StateDir(ctx context.Context) (string, error)
}

// Git returns the Repo that reads the working tree at root, the absolute path
// of its top directory, through the git on PATH.
func Git(root string) Repo {
	return branch.Git{Root: root}
}

// stateSubdir is the directory of the state directory that holds the state
// files, so they do not mix with git's own.
const stateSubdir = "wat"

// followUpTail is the last line of every follow-up, before the guard's cite.
const followUpTail = "Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report."

// Scan is one guard's check, before an agent finishes, of what its branch
// changed. The zero value is not usable.
type Scan struct {
	// Module is the name of the guard's module. It names the state file, so
	// each module reports its findings once of its own.
	Module string
	// Header is the first line of the follow-up, which introduces the
	// findings listed below it.
	Header string
	// Base is the branch the changes are measured from. It is not empty.
	Base string
	// Cite is the text the follow-up ends with. Empty adds nothing.
	Cite string
	// Findings returns the guard's findings for the changes, one line of text
	// each and none with a newline, in the order to report them. It returns
	// none when the guard has no objection. A finding that appears twice is
	// reported once.
	Findings func(changes []branch.Change) []string
}

// FollowUp returns the instruction that asks the agent to report the
// findings it has not yet reported, or "" when there are none. The findings
// are a guard's view of the changes since Base. Every finding of a follow-up
// is recorded in the module's state file, so that the next scan stays quiet
// about them: the user is asked once. A scan without findings runs no more git
// and writes nothing.
//
// The error is non-nil when Base names no commit, when git fails, or when the
// state file cannot be read or written. It is never an empty follow-up.
func (s Scan) FollowUp(ctx context.Context, repo Repo) (string, error) {
	changes, err := repo.Changes(ctx, s.Base)
	if errors.Is(err, branch.ErrNoBase) {
		return "", fmt.Errorf("the %s guard compares with the branch %q, which does not exist; set base in .wat/%s.toml: %w", s.Module, s.Base, s.Module, err)
	}
	if err != nil {
		return "", err
	}
	findings := unique(s.Findings(changes))
	if len(findings) == 0 {
		return "", nil
	}
	dir, err := repo.StateDir(ctx)
	if err != nil {
		return "", err
	}
	state, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = state.Close() }()
	file := filepath.Join(stateSubdir, s.Module+"-reported")
	reported, err := readReported(state, file)
	if err != nil {
		return "", err
	}
	fresh := slices.DeleteFunc(slices.Clone(findings), func(f string) bool { return reported[f] })
	if len(fresh) == 0 {
		return "", nil
	}
	if err := state.MkdirAll(stateSubdir, 0o750); err != nil {
		return "", err
	}
	if err := state.WriteFile(file, []byte(strings.Join(findings, "\n")+"\n"), 0o600); err != nil {
		return "", err
	}
	lines := []string{s.Header}
	for _, f := range fresh {
		lines = append(lines, "- "+f)
	}
	lines = append(lines, Reason(followUpTail, s.Cite))
	return strings.Join(lines, "\n"), nil
}

// unique returns the strings of in without repeats, in the order of their
// first appearance.
func unique(in []string) []string {
	seen := make(map[string]bool, len(in))
	var out []string
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// readReported returns the findings recorded in the state file below state, one
// per line.
// A file that does not exist records none.
func readReported(state *os.Root, file string) (map[string]bool, error) {
	data, err := state.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	reported := make(map[string]bool)
	for line := range strings.SplitSeq(string(data), "\n") {
		if line != "" {
			reported[line] = true
		}
	}
	return reported, nil
}
