package versions

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const workflowsDir = ".github/workflows"

var (
	usesLine     = regexp.MustCompile(`^\s*-?\s*uses:\s*["']?([^"'\s#]+)`)
	exactTag     = regexp.MustCompile(`@v\d+\.\d+\.\d+$`)
	workflowFile = regexp.MustCompile(`\.ya?ml$`)
)

func checkActions(_ context.Context, repo *checks.Repo) error {
	entries, err := fs.ReadDir(repo.FS, workflowsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !workflowFile.MatchString(entry.Name()) {
			continue
		}
		file := path.Join(workflowsDir, entry.Name())
		data, err := fs.ReadFile(repo.FS, file)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(data), "\n") {
			m := usesLine.FindStringSubmatch(line)
			if m == nil || strings.HasPrefix(m[1], "./") || exactTag.MatchString(m[1]) {
				continue
			}
			repo.Fail(fmt.Sprintf("%s:%d", file, i+1), m[1]+" must pin an exact @vN.N.N tag")
		}
	}
	return nil
}
