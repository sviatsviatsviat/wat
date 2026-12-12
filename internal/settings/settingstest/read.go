// Package settingstest decodes settings in tests without a .wat.json.
package settingstest

import (
	"encoding/json/jsontext"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Read decodes raw over a copy of def with settings.Decode. An empty raw keeps
// def.
func Read[S any](path string, def S, raw string) (S, error) {
	s := def
	return s, settings.Decode(path, jsontext.Value(raw), &s)
}
