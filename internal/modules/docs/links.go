package docs

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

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
