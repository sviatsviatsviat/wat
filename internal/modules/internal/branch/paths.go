package branch

import (
	"context"
	"os/exec"
	"slices"
	"strings"
)

// changedPaths returns the sorted, unique paths that differ between the
// commit mergeBase and the checkout: committed up to head, uncommitted, and
// untracked but not ignored. The paths are relative to Root and only files
// under Root are listed: --relative restricts diff output to the subtree git
// runs in and strips its prefix, as ls-files does without one. A path that
// holds a newline is an error.
func (g Git) changedPaths(ctx context.Context, mergeBase, head string) ([]string, error) {
	committed, err := g.run(
		exec.CommandContext(ctx, "git", "diff-tree", "--stdin", "-r", "--no-renames", "--relative", "--name-only", "-z"),
		mergeBase+" "+head+"\n")
	if err != nil {
		return nil, err
	}
	uncommitted, err := g.run(
		exec.CommandContext(ctx, "git", "diff", "--no-renames", "--relative", "--name-only", "-z", "HEAD", "--"), "")
	if err != nil {
		return nil, err
	}
	untracked, err := g.run(
		exec.CommandContext(ctx, "git", "ls-files", "--others", "--exclude-standard", "-z"), "")
	if err != nil {
		return nil, err
	}

	// diff-tree echoes the commit id before the paths of each input line.
	committedPaths := splitNUL(committed)
	if len(committedPaths) > 0 && committedPaths[0] == head {
		committedPaths = committedPaths[1:]
	}
	all := slices.Concat(committedPaths, splitNUL(uncommitted), splitNUL(untracked))
	slices.Sort(all)
	all = slices.Compact(all)
	for _, path := range all {
		if err := validatePath(path); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// splitNUL splits git's NUL-terminated output into its non-empty fields.
func splitNUL(out []byte) []string {
	var fields []string
	for field := range strings.SplitSeq(string(out), "\x00") {
		if field != "" {
			fields = append(fields, field)
		}
	}
	return fields
}
