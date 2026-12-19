package consent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// Git returns the Repo that reads the working tree at root, the absolute path
// of its top directory, through the git on PATH.
func Git(root string) Repo {
	return branch.Git{Root: root}
}

// FollowUpTail is the instruction that ends the follow-up of every guard: report
// each finding to the user.
const FollowUpTail = "Before finishing, list each one in your reply to the user and say whether the user already consented to it; if not, ask. If you are a subagent, put them in your final report."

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
	// Findings returns the guard's objections to the changes, one line each,
	// in report order; duplicates are reported once.
	Findings func(changes []branch.Change) []string
}

// FollowUp returns the instruction to report new findings, recording them so
// the user is asked once, or "" for none. Failures return errors.
func (s Scan) FollowUp(ctx context.Context, repo Repo) (string, error) {
	changes, err := repo.Changes(ctx, s.Base)
	if errors.Is(err, branch.ErrNoBase) {
		return "", fmt.Errorf("the %s guard compares with the branch %q, which does not exist; set hooks.base of the %s module in .wat.json: %w", s.Module, s.Base, s.Module, err)
	}
	if err != nil {
		return "", err
	}
	findings := unique(s.Findings(changes))
	if len(findings) == 0 {
		return "", nil
	}
	reported, err := ReadReported(ctx, repo, s.Module)
	if err != nil {
		return "", err
	}
	fresh := slices.DeleteFunc(slices.Clone(findings), func(f string) bool { return reported[f] })
	if len(fresh) == 0 {
		return "", nil
	}
	if err := WriteReported(ctx, repo, s.Module, findings); err != nil {
		return "", err
	}
	lines := []string{s.Header}
	for _, f := range fresh {
		lines = append(lines, "- "+f)
	}
	lines = append(lines, Reason(FollowUpTail, s.Cite))
	return strings.Join(lines, "\n"), nil
}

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
