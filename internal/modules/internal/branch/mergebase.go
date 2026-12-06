package branch

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// mergeBase returns the commit where head left base. head and base are commit
// ids. It is head itself when base already contains it.
//
// git rev-list prints the boundary of "head ^base" with a "-" prefix: the
// commits of base that the branch's commits descend from. One boundary commit
// is the merge base. Several appear when the branch merged base in, and then
// the ones that another boundary commit descends from are redundant.
func (g Git) mergeBase(ctx context.Context, head, base string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-list", "--stdin", "--boundary")
	out, err := g.run(cmd, head+"\n^"+base+"\n")
	if err != nil {
		return "", err
	}
	var boundary []string
	commits := 0
	for line := range strings.SplitSeq(string(out), "\n") {
		switch {
		case line == "":
		case strings.HasPrefix(line, "-"):
			boundary = append(boundary, line[1:])
		default:
			commits++
		}
	}
	if len(boundary) == 0 {
		if commits > 0 {
			return "", fmt.Errorf("HEAD and %s share no history", base)
		}
		return head, nil
	}
	for _, candidate := range boundary {
		redundant, err := g.reachableFromAny(ctx, candidate, boundary)
		if err != nil {
			return "", err
		}
		if !redundant {
			return candidate, nil
		}
	}
	return "", errors.New("no merge base among the boundary commits")
}

// reachableFromAny reports whether commit is an ancestor of one of the other
// commits in others. All are commit ids.
func (g Git) reachableFromAny(ctx context.Context, commit string, others []string) (bool, error) {
	var in strings.Builder
	in.WriteString(commit + "\n")
	for _, other := range others {
		if other != commit {
			in.WriteString("^" + other + "\n")
		}
	}
	cmd := exec.CommandContext(ctx, "git", "rev-list", "--stdin", "--count")
	out, err := g.run(cmd, in.String())
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "0", nil
}
