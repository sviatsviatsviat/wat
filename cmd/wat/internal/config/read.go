package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// Read decodes root/.wat.json once. A missing file reads as {}, so every module
// has its defaults. Register the modules through the returned File, then call
// Validate to report unknown or malformed entries. The error is non-nil when
// the file cannot be read or is not a JSON object. A null file reads as {}.
func Read(root string) (*File, error) {
	path := filepath.Join(root, project.FileName)
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", project.FileName, err)
	}
	return &File{raw: raw}, nil
}
