package checks

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

// Repo is what the checks of one run inspect and report to; it is not safe for
// concurrent use. Errors of its git functions include git's standard error.
type Repo struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// FS reads files under Root by slash-separated relative paths. NewRepo
	// sets os.DirFS(Root), so fs.Lstat does not follow symlinks.
	FS fs.FS
	// TrackedFiles returns git's tracked files as slash-separated paths
	// relative to Root, in git's order. They may be gone from the checkout.
	TrackedFiles func(ctx context.Context) ([]string, error)
	// UnignoredFiles is TrackedFiles plus the untracked files that .gitignore
	// does not ignore ("git ls-files -z --cached --others
	// --exclude-standard").
	UnignoredFiles func(ctx context.Context) ([]string, error)
	// Tags returns the names of the tags reachable from HEAD ("git tag
	// --merged HEAD"), sorted by name, empty when there are none. A HEAD with
	// no commit is an error.
	Tags func(ctx context.Context) ([]string, error)
	// CommitMessage is the text of the file that git passes to its commit-msg
	// hook, comment lines included. Only a check that NeedsCommitMessage may
	// read it.
	CommitMessage string

	findings []string
}

// NewRepo returns the Repo for the repository at root, using the git on PATH.
func NewRepo(root string) *Repo {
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
	}
}

func listLines(cmd *exec.Cmd, sep string) ([]string, error) {
	// Git separates paths with NUL because a path may hold a newline.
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

// Fail records a violation. where is usually a repository-relative path with an
// optional line, such as "docs/a.md:3", and may be empty.
func (r *Repo) Fail(where, message string) {
	line := message
	if where != "" {
		line = fmt.Sprintf("%s: %s", where, message)
	}
	r.findings = append(r.findings, line)
}

// Findings returns a copy of the violations in Fail order, as "where: message"
// or "message", after what Check.Run puts before them. It is nil when there are
// none.
func (r *Repo) Findings() []string {
	return append([]string(nil), r.findings...)
}
