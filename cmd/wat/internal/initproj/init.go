package initproj

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// Init writes content, the effective configuration, to root/.wat.json, which
// replaces an existing file, and creates root when it does not exist. It
// reports to out whether the file was created or updated. The caller has
// already validated an existing file, so Init never overwrites a configuration
// that could not be read.
func Init(root string, content []byte, deps Deps, out io.Writer) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}
	path := filepath.Join(absRoot, project.FileName)
	existed, err := pathExists(path, deps)
	if err != nil {
		return err
	}
	if err := deps.MkdirAll(absRoot, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", absRoot, err)
	}
	if err := deps.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	verb := "created"
	if existed {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, project.FileName)
	return nil
}

func pathExists(path string, deps Deps) (bool, error) {
	_, err := deps.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}
