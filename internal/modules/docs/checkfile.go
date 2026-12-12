package docs

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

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

var codeFence = regexp.MustCompile("(?s)```.*?```")

var inlineLink = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

var elsewhere = regexp.MustCompile(`^(https?:|mailto:|#)`)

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
		return fmt.Sprintf("link %s leaves the repository", target), nil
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
