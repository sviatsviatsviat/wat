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
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Read decodes root/.wat.json once. A missing file reads as {}, so every module
// has its defaults. Register the modules through the returned File, then call
// Validate to report unknown or malformed entries. The error is non-nil when
// the file cannot be read or is not a JSON object.
func Read(root string) (*File, error) {
	path := filepath.Join(root, project.FileName)
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var whole jsontext.Value
	if err := json.Unmarshal(data, &whole); err != nil {
		return nil, fmt.Errorf("%s: %w", project.FileName, err)
	}
	if whole.Kind() != '{' {
		return nil, fmt.Errorf("%s: want an object, got %s", project.FileName, settings.DescribeKind(whole.Kind()))
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(whole, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", project.FileName, err)
	}
	return &File{raw: raw}, nil
}
