package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Layout names for a wat project.
const (
	// ProjectDirEnv overrides project-root discovery when set.
	ProjectDirEnv = "WAT_PROJECT_DIR"
	// FileName is the configuration file under a repository root.
	FileName = ".wat.json"
)

// Deps holds injectable filesystem dependencies for project discovery.
type Deps struct {
	Getenv func(string) string
	Getwd  func() (string, error)
	Stat   func(string) (os.FileInfo, error)
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{
		Getenv: os.Getenv,
		Getwd:  os.Getwd,
		Stat:   os.Stat,
	}
}

// ResolveRoot finds the repository root, the directory that contains a regular
// file named FileName, using ProjectDirEnv, which names that directory, when set
// and otherwise walking upward from the current working directory. A project
// needs only that file, because it holds all of wat's configuration.
func ResolveRoot(deps Deps) (string, error) {
	if root := strings.TrimSpace(deps.Getenv(ProjectDirEnv)); root != "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", ProjectDirEnv, err)
		}
		if err := mustBeFile(filepath.Join(abs, FileName), deps); err != nil {
			return "", fmt.Errorf("%s does not contain a %s file: %w", abs, FileName, err)
		}
		return abs, nil
	}

	cwd, err := deps.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	dir := cwd
	for {
		if mustBeFile(filepath.Join(dir, FileName), deps) == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s found from %s (run \"wat init\" first)", FileName, cwd)
		}
		dir = parent
	}
}

func mustBeFile(path string, deps Deps) error {
	info, err := deps.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	return nil
}
