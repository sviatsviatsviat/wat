package settings

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// Decode merges the JSON object table over the defaults in s, then calls s's
// Validate, if any. An empty table keeps the defaults; arrays replace, null
// zeroes. Errors are prefixed with path.
func Decode(path string, table jsontext.Value, s any) error {
	if len(table) > 0 {
		if err := json.Unmarshal(table, s, json.RejectUnknownMembers(true)); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if v, ok := s.(interface{ Validate() error }); ok {
		return Field(path, v.Validate())
	}
	return nil
}
