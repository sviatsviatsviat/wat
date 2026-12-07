package branch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode"
)

// ErrNoBase reports that the base does not name a commit: no such branch or
// commit exists, or the repository has no commit yet. Callers match it with
// errors.Is.
var ErrNoBase = errors.New("the base does not name a commit")

// Git reads one repository through the git on PATH. The zero value is not
// usable; set Root.
type Git struct {
	// Root is the absolute path of the directory git runs in. It may be the
	// top of the working tree or a directory below it. Every path the methods
	// return or accept is relative to it, and files outside it are ignored.
	Root string
}

// Changes returns the files the branch changed since it left base, sorted by
// path. The branch is what HEAD and the checkout hold: a file counts when a
// commit after the merge base of base and HEAD changed it, when it has
// uncommitted changes, or when it is untracked and not ignored. Files whose
// text equals the merge base's, binary files (a NUL byte in the first 8000
// bytes, as git judges) and directories such as submodules are left out.
//
// The error wraps ErrNoBase when base does not name a commit or HEAD has no
// commit yet. It is a different error when base is malformed, when base and
// HEAD share no history, when a path holds a newline, or when git fails; a
// git failure includes the command and git's standard error.
func (g Git) Changes(ctx context.Context, base string) ([]Change, error) {
	if err := validateBase(base); err != nil {
		return nil, err
	}
	baseSHA, err := g.resolveCommit(ctx, base)
	if err != nil {
		return nil, err
	}
	head, err := g.resolveCommit(ctx, "HEAD")
	if err != nil {
		return nil, err
	}
	mergeBase, err := g.mergeBase(ctx, head, baseSHA)
	if err != nil {
		return nil, err
	}
	paths, err := g.changedPaths(ctx, mergeBase, head)
	if err != nil {
		return nil, err
	}
	old, err := g.readBase(ctx, mergeBase, paths)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(g.Root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	var changes []Change
	for i, path := range paths {
		now, err := readCheckout(root, path)
		if err != nil {
			return nil, err
		}
		if old[i].skip || now.skip || old[i] == now {
			continue
		}
		changes = append(changes, Change{
			Path: path, Old: old[i].text, New: now.text,
			OldExists: old[i].exists, NewExists: now.exists,
		})
	}
	return changes, nil
}

// ExistsOnBase reports whether base has a file or directory at path, a
// slash-separated path relative to Root. The error wraps ErrNoBase when base
// does not name a commit. It is a different error when base is malformed,
// when path is empty or holds a newline, or when git fails.
func (g Git) ExistsOnBase(ctx context.Context, base, path string) (bool, error) {
	if err := validateBase(base); err != nil {
		return false, err
	}
	if path == "" {
		return false, errors.New("the path is empty")
	}
	if err := validatePath(path); err != nil {
		return false, err
	}
	baseSHA, err := g.resolveCommit(ctx, base)
	if err != nil {
		return false, err
	}
	prefix, err := g.prefix(ctx)
	if err != nil {
		return false, err
	}
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch-check")
	out, err := g.run(cmd, fmt.Sprintf("%s:%s%s\n", baseSHA, prefix, path))
	if err != nil {
		return false, err
	}
	return !strings.HasSuffix(strings.TrimSpace(string(out)), " missing"), nil
}

// StateDir returns the absolute path of the git directory of Root's working
// tree, where a hook may keep state files. A linked working tree has its own
// directory, so state does not leak between working trees, and git does not
// track it. The directory exists. The error includes git's standard error when
// Root is not in a git repository.
func (g Git) StateDir(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--absolute-git-dir")
	out, err := g.run(cmd, "")
	if err != nil {
		return "", err
	}
	return filepath.FromSlash(strings.TrimRight(string(out), "\r\n")), nil
}

// run starts cmd in Root with stdin on its standard input and returns its
// standard output. The error includes the command and git's trimmed standard
// error. The caller builds cmd from string literals only.
func (g Git) run(cmd *exec.Cmd, stdin string) ([]byte, error) {
	cmd.Dir = g.Root
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// prefix returns the slash-separated path from the top of the working tree to
// Root, with a trailing slash, or "" when Root is the top. A commit names
// files from the top, so it goes before a Root-relative path in "<rev>:<path>".
func (g Git) prefix(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-prefix")
	out, err := g.run(cmd, "")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

// resolveCommit returns the id of the commit that rev names, or an error
// wrapping ErrNoBase when it names none. rev is a validated base or "HEAD".
func (g Git) resolveCommit(ctx context.Context, rev string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch-check")
	out, err := g.run(cmd, rev+"^{commit}\n")
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(out))
	if len(fields) != 3 || fields[1] != "commit" {
		return "", fmt.Errorf("%q: %w", rev, ErrNoBase)
	}
	return fields[0], nil
}

// validateBase refuses a base that git could read as an option or that cannot
// be written as one line of standard input.
func validateBase(base string) error {
	if base == "" {
		return errors.New("the base is empty")
	}
	if strings.HasPrefix(base, "-") {
		return fmt.Errorf("the base %q starts with a dash", base)
	}
	if strings.ContainsFunc(base, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return fmt.Errorf("the base %q holds white space or a control character", base)
	}
	return nil
}

// validatePath refuses a path that cannot be written as one line of standard
// input.
func validatePath(path string) error {
	if strings.Contains(path, "\n") {
		return fmt.Errorf("the path %q holds a newline, which git cannot read from a line", path)
	}
	return nil
}

// mergeBase returns the commit where head left base. head and base are commit
// ids. It is head itself when base already contains it.
//
// git rev-list prints the boundary of "head ^base" with a "-" prefix: the
// commits of base that the branch's commits descend from. One boundary commit
// is the merge base. Several appear when the branch merged base in, and then
// the ones that another boundary commit descends from are redundant.
func (g Git) mergeBase(ctx context.Context, head, base string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-list", "--stdin", "--boundary")
	out, err := g.run(cmd, fmt.Sprintf("%s\n^%s\n", head, base))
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
			fmt.Fprintf(&in, "^%s\n", other)
		}
	}
	cmd := exec.CommandContext(ctx, "git", "rev-list", "--stdin", "--count")
	out, err := g.run(cmd, in.String())
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "0", nil
}

// changedPaths returns the sorted, unique paths that differ between the
// commit mergeBase and the checkout: committed up to head, uncommitted, and
// untracked but not ignored. The paths are relative to Root and only files
// under Root are listed: --relative restricts diff output to the subtree git
// runs in and strips its prefix, as ls-files does without one. A path that
// holds a newline is an error.
func (g Git) changedPaths(ctx context.Context, mergeBase, head string) ([]string, error) {
	committed, err := g.run(
		exec.CommandContext(ctx, "git", "diff-tree", "--stdin", "-r", "--no-renames", "--relative", "--name-only", "-z"),
		fmt.Sprintf("%s %s\n", mergeBase, head))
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

// readBase returns, for each of paths in order, the snapshot of the file in
// the commit at ref, reading them with one git process. The paths are
// relative to Root and already validated to hold no newline.
func (g Git) readBase(ctx context.Context, ref string, paths []string) ([]snapshot, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	prefix, err := g.prefix(ctx)
	if err != nil {
		return nil, err
	}
	var in strings.Builder
	for _, path := range paths {
		fmt.Fprintf(&in, "%s:%s%s\n", ref, prefix, path)
	}
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch")
	out, err := g.run(cmd, in.String())
	if err != nil {
		return nil, err
	}
	snapshots := make([]snapshot, 0, len(paths))
	for _, path := range paths {
		var snap snapshot
		snap, out, err = parseObject(out)
		if err != nil {
			return nil, fmt.Errorf("reading %q at %s: %w", path, ref, err)
		}
		snapshots = append(snapshots, snap)
	}
	return snapshots, nil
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

// newSnapshot returns the snapshot of content, which is skipped when binary.
func newSnapshot(content []byte) snapshot {
	head := content[:min(len(content), binarySniffLen)]
	if bytes.IndexByte(head, 0) >= 0 {
		return snapshot{exists: true, skip: true}
	}
	return snapshot{text: string(content), exists: true}
}

// binarySniffLen is how many leading bytes git inspects for a NUL byte to
// call a file binary.
const binarySniffLen = 8000

// parseObject reads one answer of "git cat-file --batch" from the start of
// out and returns it with the rest of out. An answer is either
// "<name> missing\n" or "<id> <type> <size>\n<size bytes>\n".
func parseObject(out []byte) (snapshot, []byte, error) {
	header, rest, found := bytes.Cut(out, []byte("\n"))
	if !found {
		return snapshot{}, nil, errors.New("git ended before the answer did")
	}
	if bytes.HasSuffix(header, []byte(" missing")) {
		return snapshot{}, rest, nil
	}
	fields := strings.Fields(string(header))
	if len(fields) != 3 {
		return snapshot{}, nil, fmt.Errorf("unexpected answer %q", header)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size < 0 || len(rest) < size+1 {
		return snapshot{}, nil, fmt.Errorf("unexpected answer %q", header)
	}
	content, rest := rest[:size], rest[size+1:]
	if fields[1] != "blob" {
		return snapshot{exists: true, skip: true}, rest, nil
	}
	return newSnapshot(content), rest, nil
}

// readCheckout returns the snapshot of the file at path in root as it is now.
// A path that names nothing is absent. A symbolic link is read as its target,
// which is what git stores for it. root confines the read to the working tree.
func readCheckout(root *os.Root, path string) (snapshot, error) {
	name := filepath.FromSlash(path)
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return snapshot{}, nil
	}
	if err != nil {
		return snapshot{}, err
	}
	var content []byte
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := root.Readlink(name)
		if err != nil {
			return snapshot{}, err
		}
		content = []byte(filepath.ToSlash(target))
	case info.Mode().IsRegular():
		content, err = root.ReadFile(name)
		if err != nil {
			return snapshot{}, err
		}
	default:
		return snapshot{exists: true, skip: true}, nil
	}
	return newSnapshot(content), nil
}
