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
	// DirName is the project directory under a repository root.
	DirName = ".wat"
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

// Dir returns the .wat directory path under root.
func Dir(root string) string {
	return filepath.Join(root, DirName)
}

// ResolveRoot finds the repository root, the directory that contains a .wat/
// directory, using ProjectDirEnv when set and otherwise walking upward from
// the current working directory. A project needs only the .wat/ directory,
// because it holds nothing but module TOML configuration.
func ResolveRoot(deps Deps) (string, error) {
	if root := strings.TrimSpace(deps.Getenv(ProjectDirEnv)); root != "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", ProjectDirEnv, err)
		}
		if err := mustBeDir(Dir(abs), deps); err != nil {
			return "", fmt.Errorf("%s does not contain a %s/ directory: %w", abs, DirName, err)
		}
		return abs, nil
	}

	cwd, err := deps.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	dir := cwd
	for {
		if mustBeDir(Dir(dir), deps) == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s/ directory found from %s (run \"wat init\" first)", DirName, cwd)
		}
		dir = parent
	}
}

func mustBeDir(path string, deps Deps) error {
	info, err := deps.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	return nil
}
