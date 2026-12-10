package initproj

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Init creates root/.wat/ when it is missing and, for every module that build
// returns, a .wat/<module>.toml that enables every check and hook of the
// module and sets each of their settings at its default. build receives the
// setting.Store that records those defaults as the modules bind their
// settings. A file that already exists is never read or overwritten, so a
// repository's edits survive a re-run. Init reports each path it created or
// kept on out, in module order, and stops at the first error.
func Init(root string, build func(setting.Store) []modules.Module, deps Deps, out io.Writer) error {
	defaults := defaultsStore{}
	mods := build(defaults)
	if err := modules.Validate(mods); err != nil {
		return fmt.Errorf("invalid module list: %w", err)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	watDir := project.Dir(absRoot)
	created, err := ensureDir(watDir, deps)
	if err != nil {
		return err
	}
	report(out, created, project.DirName+"/")

	for _, m := range mods {
		name := m.Name + config.Ext
		path := filepath.Join(watDir, name)
		exists, err := pathExists(path, deps)
		if err != nil {
			return err
		}
		if !exists {
			content, err := template(m, defaults.of(m.Name))
			if err != nil {
				return fmt.Errorf("template for module %s: %w", m.Name, err)
			}
			if err := deps.WriteFile(path, []byte(content), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", path, err)
			}
		}
		report(out, !exists, fmt.Sprintf("%s/%s", project.DirName, name))
	}
	return nil
}

func ensureDir(dir string, deps Deps) (created bool, err error) {
	info, err := deps.Stat(dir)
	switch {
	case err == nil && info.IsDir():
		return false, nil
	case err == nil:
		return false, fmt.Errorf("%s exists and is not a directory", dir)
	case !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("stat %s: %w", dir, err)
	}
	if err := deps.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("create %s: %w", dir, err)
	}
	return true, nil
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

func report(out io.Writer, created bool, path string) {
	verb := "kept"
	if created {
		verb = "created"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, path)
}
