package checksapi

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

// Repo is the repository a check inspects and the sink for its findings. A
// Repo belongs to one check run and is not safe for concurrent use.
type Repo struct {
	// Root is the absolute path of the directory that contains .wat/.
	Root string
	// FS reads the files under Root by slash-separated paths relative to it,
	// such as the paths git lists. NewRepo sets os.DirFS(Root), which
	// implements fs.ReadLinkFS, so fs.Lstat reports a symlink instead of
	// following it. A test may replace it, for example with an fstest.MapFS.
	FS fs.FS
	// TrackedFiles returns the files git tracks ("git ls-files -z"):
	// slash-separated paths relative to Root, in git's order. A path may name
	// a file no longer in the checkout. The result is empty when git lists
	// nothing. The error is non-nil when git could not start or exited
	// non-zero, and then includes git's standard error. NewRepo sets one that
	// runs the git on PATH; a test may replace it.
	TrackedFiles func(ctx context.Context) ([]string, error)
	// UnignoredFiles returns the files git tracks plus the untracked files
	// that .gitignore does not ignore ("git ls-files -z --cached --others
	// --exclude-standard"): slash-separated paths relative to Root, in git's
	// order. A path may name a file no longer in the checkout. The result is
	// empty when git lists nothing. The error is non-nil when git could not
	// start or exited non-zero, and then includes git's standard error.
	// NewRepo sets one that runs the git on PATH; a test may replace it.
	UnignoredFiles func(ctx context.Context) ([]string, error)
	// Tags returns the names of the tags reachable from HEAD ("git tag
	// --merged HEAD"): in git's order, which sorts by name. The result is empty
	// when there are none. The error is non-nil when git could not start or
	// exited non-zero, for example in a repository whose HEAD has no commit,
	// and then includes git's standard error. NewRepo sets one that runs the
	// git on PATH; a test may replace it.
	Tags func(ctx context.Context) ([]string, error)
	// Options holds the check's options as the repository configured them:
	// the value Check.Options returned, with the keys of the check's table
	// decoded into it. It is nil when the check takes no options. NewRepo
	// leaves it nil; the runner sets it before calling Run.
	Options any

	module   string
	check    string
	findings []Finding
}

// NewRepo returns the Repo for one run of the named check of the named
// module against the repository at root, reading its files with
// os.DirFS(root) and listing its files and tags with TrackedFiles,
// UnignoredFiles and Tags, which run the git on PATH in root.
func NewRepo(root, moduleName, checkName string) *Repo {
	return &Repo{
		Root: root,
		FS:   os.DirFS(root),
		TrackedFiles: func(ctx context.Context) ([]string, error) {
			cmd := exec.CommandContext(ctx, "git", "ls-files", "-z")
			cmd.Dir = root
			return listLines(cmd, "\x00")
		},
		UnignoredFiles: func(ctx context.Context) ([]string, error) {
			cmd := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
			cmd.Dir = root
			return listLines(cmd, "\x00")
		},
		Tags: func(ctx context.Context) ([]string, error) {
			cmd := exec.CommandContext(ctx, "git", "tag", "--merged", "HEAD")
			cmd.Dir = root
			return listLines(cmd, "\n")
		},
		module: moduleName,
		check:  checkName,
	}
}

// listLines runs cmd and splits its standard output at sep into the non-empty
// items. Git separates paths with NUL because a path may hold a newline; a tag
// name may not.
func listLines(cmd *exec.Cmd, sep string) ([]string, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, strings.TrimSpace(stderr.String()))
	}
	var items []string
	for item := range strings.SplitSeq(string(out), sep) {
		if item != "" {
			items = append(items, item)
		}
	}
	return items, nil
}

// Fail records a violation of the check that owns r. where locates it and may
// be empty; message says what is wrong.
func (r *Repo) Fail(where, message string) {
	r.findings = append(r.findings, Finding{Module: r.module, Check: r.check, Where: where, Message: message})
}

// Findings returns the violations recorded by Fail, in the order they were
// recorded. The result is a copy; it is nil when none were recorded.
func (r *Repo) Findings() []Finding {
	return append([]Finding(nil), r.findings...)
}
