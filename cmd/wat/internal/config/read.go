package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// FileName is the configuration file of a wat project, in its root directory.
const FileName = ".wat.json"

// Read decodes root/.wat.json. A missing or null file reads as {}.
func Read(root string) (*File, error) {
	path := filepath.Join(root, FileName)
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	return &File{raw: raw}, nil
}
