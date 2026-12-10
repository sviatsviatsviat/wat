package docs

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// checks returns the checks of the docs module, in the order they run. They take no settings.
func checks(setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.Plain("links", "Relative links in Markdown files point to files of the repository.", checkLinks),
	}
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
