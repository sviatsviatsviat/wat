// Package settingtest helps the tests of a settings struct and of a module
// read settings without a configuration file.
package settingtest

import (
	"encoding/json/jsontext"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Read merges the JSON object raw over a copy of def and validates it, as a
// Source does for the table at path, and returns the value with the error of
// setting.Decode, nil when the table is valid. An empty raw is a table the
// file omits.
func Read[S any](path string, def S, raw string) (S, error) {
	s := def
	return s, setting.Decode(path, jsontext.Value(raw), &s)
}
