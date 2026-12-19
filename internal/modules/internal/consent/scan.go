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

// Git returns the Repo that reads the working tree at root, the absolute path
// of its top directory, through the git on PATH.
func Git(root string) Repo {
	return branch.Git{Root: root}
}

const (
	followUpTail = "Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report."
	stateSubdir  = "wat"
)

// Scan is one guard's check of what changed since Base, reported once per
// Record. The zero value is not usable.
type Scan struct {
	// Record names the state file of what was reported. A module that scans
	// at several moments keeps a record for each, so each reports once of its
	// own.
	Record string
	// Header is the first line of the follow-up, which introduces the
	// findings listed below it.
	Header string
	// Base is the revision the changes are measured from. It is not empty.
	Base string
	// NoBase is what the error says when Base names no commit, ahead of the
	// cause.
	NoBase string
	// Cite is the text the follow-up ends with. Empty adds nothing.
	Cite string
	// Findings returns the guard's objections to the changes in report order;
	// findings with one key are reported once.
	Findings func(changes []branch.Change) []Finding
}

// FollowUp returns the instruction to report new findings, recording their
// keys, one per line, so the user is asked once, or "" for none. Failures
// return errors.
func (s Scan) FollowUp(ctx context.Context, repo Repo) (string, error) {
	changes, err := repo.Changes(ctx, s.Base)
	if errors.Is(err, branch.ErrNoBase) {
		return "", fmt.Errorf("%s: %w", s.NoBase, err)
	}
	if err != nil {
		return "", err
	}
	findings := unique(s.Findings(changes))
	if len(findings) == 0 {
		return "", nil
	}
	reported, err := readReported(ctx, repo, s.Record)
	if err != nil {
		return "", err
	}
	fresh := slices.DeleteFunc(slices.Clone(findings), func(f Finding) bool { return reported[f.Key] })
	if len(fresh) == 0 {
		return "", nil
	}
	keys := make([]string, len(findings))
	for i, f := range findings {
		keys[i] = f.Key
	}
	if err := writeReported(ctx, repo, s.Record, keys); err != nil {
		return "", err
	}
	lines := []string{s.Header}
	for _, f := range fresh {
		lines = append(lines, "- "+f.Text)
	}
	lines = append(lines, Reason(followUpTail, s.Cite))
	return strings.Join(lines, "\n"), nil
}

func unique(in []Finding) []Finding {
	seen := make(map[string]bool, len(in))
	var out []Finding
	for _, f := range in {
		if !seen[f.Key] {
			seen[f.Key] = true
			out = append(out, f)
		}
	}
	return out
}

func reportedFile(record string) string {
	return filepath.Join(stateSubdir, record+"-reported")
}

func readReported(ctx context.Context, repo Repo, record string) (map[string]bool, error) {
	state, err := openState(ctx, repo)
	if err != nil {
		return nil, err
	}
	defer func() { _ = state.Close() }()
	data, err := state.ReadFile(reportedFile(record))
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

func writeReported(ctx context.Context, repo Repo, record string, keys []string) error {
	state, err := openState(ctx, repo)
	if err != nil {
		return err
	}
	defer func() { _ = state.Close() }()
	if err := state.MkdirAll(stateSubdir, 0o750); err != nil {
		return err
	}
	return state.WriteFile(reportedFile(record), []byte(strings.Join(keys, "\n")+"\n"), 0o600)
}

func openState(ctx context.Context, repo Repo) (*os.Root, error) {
	dir, err := repo.StateDir(ctx)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}
