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

// WatFile is the name of the configuration file in the directory wat runs in.
const WatFile = ".wat.json"

// Load applies the .wat.json in getwd's directory, or the defaults without one,
// to the modules build registers. On error registry and encode are nil, and root
// too if getwd failed.
func Load(getwd func() (string, error), build func(settings.Config) *modules.Registry) (root string, registry *modules.Registry, encode func() ([]byte, error), err error) {
	root, err = getwd()
	if err != nil {
		return "", nil, nil, fmt.Errorf("getwd: %w", err)
	}
	cfg, err := readConfig(root)
	if err != nil {
		return root, nil, nil, err
	}
	registry = build(cfg)
	if err := cfg.validate(); err != nil {
		return root, nil, nil, err
	}
	return root, registry, cfg.encode, nil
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
