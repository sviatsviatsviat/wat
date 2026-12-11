// Package settingstest helps the tests of a settings struct and of a module
// read settings without a configuration file.
package settingstest

import (
	"encoding/json/jsontext"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Read merges the JSON object raw over a copy of def and validates it, as
// settings.Decode does for a Config.BindSettings call at path, and returns the value with the error of
// settings.Decode, nil when the table is valid. An empty raw is a table the
// file omits.
func Read[S any](path string, def S, raw string) (S, error) {
	s := def
	return s, settings.Decode(path, jsontext.Value(raw), &s)
}
