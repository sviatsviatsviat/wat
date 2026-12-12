package shared

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// ReadHookFile decodes a native hook config file into dest. An absent file leaves
// dest unchanged. Read and parse errors include the config path.
func ReadHookFile(path string, dest any, read func(string) ([]byte, error)) error {
	data, err := read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
