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
	// Base is the revision that the checks of a branch compare it with, such as
	// "main". NewRepo leaves it empty.
	Base string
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

	findings []string
	warnings []Warning
}

// NewRepo returns the Repo for the repository at root, using the git on PATH.
func NewRepo(root string) *Repo {
	return &Repo{
		Root: root,
		FS:   os.DirFS(root),
		TrackedFiles: func(ctx context.Context) ([]string, error) {
			cmd := exec.CommandContext(ctx, "git", "ls-files", "-z")
			cmd.Dir = root
			return listFiles(cmd)
		},
		UnignoredFiles: func(ctx context.Context) ([]string, error) {
			cmd := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
			cmd.Dir = root
			return listFiles(cmd)
		},
	}
}

func listFiles(cmd *exec.Cmd) ([]string, error) {
	// Git separates paths with NUL because a path may hold a newline.
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, strings.TrimSpace(stderr.String()))
	}
	var paths []string
	for p := range strings.SplitSeq(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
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

// Warn records a warning about file, a repository-relative path. line is
// 1-based, or 0 when no line of the file shows what was found.
func (r *Repo) Warn(file string, line int, message string) {
	r.warnings = append(r.warnings, Warning{File: file, Line: line, Message: message})
}

// Warnings returns a copy of the warnings in Warn order. It is nil when there
// are none.
func (r *Repo) Warnings() []Warning {
	return append([]Warning(nil), r.warnings...)
}
