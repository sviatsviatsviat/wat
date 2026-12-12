package shared

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// OpenProject loads the project of the directory getwd returns.
func OpenProject(getwd func() (string, error), build func(settings.Config) *modules.Registry) Project {
	dir, err := getwd()
	if err != nil {
		return Project{Err: fmt.Errorf("getwd: %w", err)}
	}
	return loadProject(dir, build)
}

func loadProject(root string, build func(settings.Config) *modules.Registry) Project {
	cfg, err := readConfig(root)
	if err != nil {
		return Project{Root: root, Err: err}
	}
	registry := build(cfg)
	if err := cfg.validate(); err != nil {
		return Project{Root: root, Err: err}
	}
	return Project{Root: root, Checks: registry.Checks(), Hooks: registry.Hooks(), config: cfg}
}

func readConfig(root string) (*config, error) {
	// A missing file is an empty object: every module runs with its defaults.
	path := filepath.Join(root, WatFile)
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", WatFile, err)
	}
	return &config{raw: raw}, nil
}
