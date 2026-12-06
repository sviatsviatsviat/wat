package docs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

var (
	// codeFence is a fenced code block, whose text is code, not links.
	codeFence = regexp.MustCompile("(?s)```.*?```")
	// inlineLink is a Markdown link or image with an optional title; its
	// first group is the target.
	inlineLink = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	// elsewhere is a target outside the repository or inside the same file.
	elsewhere = regexp.MustCompile(`^(https?:|mailto:|#)`)
)

// Checks returns the checks of the docs module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{{
		Name:    "links",
		Summary: "Relative links in Markdown files point to files of the repository.",
		Run:     checkLinks,
	}}
}

// checkLinks reads every Markdown file (".md") that git tracks or would track
// (untracked and not ignored), so that ignored output and dependencies are not
// judged. Files are read in path order: git lists untracked files after
// tracked ones.
func checkLinks(ctx context.Context, repo *checksapi.Repo) error {
	files, err := repo.UnignoredFiles(ctx)
	if err != nil {
		return err
	}
	var paths []string
	for _, p := range files {
		if strings.HasSuffix(p, ".md") {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	for _, p := range paths {
		data, err := fs.ReadFile(repo.FS, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := checkFile(repo, p, string(data)); err != nil {
			return err
		}
	}
	return nil
}

// checkFile reports each relative link of the Markdown text of file that does
// not resolve, at its line.
func checkFile(repo *checksapi.Repo, file, text string) error {
	// Blank the code blocks line for line, so that line numbers still count.
	text = codeFence.ReplaceAllStringFunc(text, func(block string) string {
		return strings.Repeat("\n", strings.Count(block, "\n"))
	})
	for _, m := range inlineLink.FindAllStringSubmatchIndex(text, -1) {
		target := text[m[2]:m[3]]
		if elsewhere.MatchString(target) {
			continue
		}
		problem, err := resolve(repo.FS, file, target)
		if err != nil {
			return err
		}
		if problem != "" {
			repo.Fail(fmt.Sprintf("%s:%d", file, strings.Count(text[:m[0]], "\n")+1), problem)
		}
	}
	return nil
}

// resolve says what is wrong with target, a link in file, or returns "" when
// something is there. A target starting with "/" is relative to the
// repository root, as on GitHub; any other is relative to file's directory.
// The error is non-nil only when the file system could not tell.
func resolve(fsys fs.FS, file, target string) (string, error) {
	p, _, _ := strings.Cut(target, "#")
	p, err := url.PathUnescape(p)
	if err != nil {
		return "malformed link " + target, nil
	}
	if strings.HasPrefix(p, "/") {
		p = path.Clean(strings.TrimLeft(p, "/"))
	} else {
		p = path.Join(path.Dir(file), p)
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		return "link " + target + " leaves the repository", nil
	}
	// Lstat: a link to a symlink is fine even when the symlink is broken.
	_, err = fs.Lstat(fsys, p)
	switch {
	case err == nil:
		return "", nil
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR), errors.Is(err, fs.ErrInvalid):
		return "broken link " + target, nil
	}
	return "", err
}
