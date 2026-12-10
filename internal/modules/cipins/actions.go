package cipins

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// workflowsDir is where GitHub reads workflow files.
const workflowsDir = ".github/workflows"

var (
	// usesLine is a "uses:" key of a workflow step, with an optional list dash
	// and quote; its first group is the reference.
	usesLine = regexp.MustCompile(`^\s*-?\s*uses:\s*["']?([^"'\s#]+)`)
	// exactTag ends a reference that is pinned to an exact version tag.
	exactTag = regexp.MustCompile(`@v\d+\.\d+\.\d+$`)
	// workflowFile is the name of a workflow file.
	workflowFile = regexp.MustCompile(`\.ya?ml$`)
)

// checks returns the checks of the ci-pins module, in the order they run. They take no settings.
func checks(setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.Plain("actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions),
	}
}

// checkActions reports each "uses:" of the workflows in .github/workflows
// that does not end in an exact @vN.N.N tag, at its line. A repository
// without that directory passes. Actions in the repository ("./…") have no
// version and are skipped; "docker://" references are reported. Composite
// actions are not read. Files are read in name order.
func checkActions(_ context.Context, repo *checksapi.Repo) error {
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
