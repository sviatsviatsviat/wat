package settings

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// Decode merges table over the value that s points at and validates the
// result. s holds the defaults on entry, and a key that table omits keeps its
// default; an array in table replaces the default array, and each of its
// elements starts from zero values. A null sets its key to the zero value.
// path names the table in the configuration, such as "files", and prefixes
// each error.
//
// table is a JSON object, or empty for a table the file omits. An unknown key
// or a value of the wrong type is json.Unmarshal's error, and, only for a value
// that decoded, each error of its Validate method, which s may have, is
// "<path>.<key>: <message>". A decode problem stops the decoding of the table
// at the first one and skips Validate, which would judge a half-merged value.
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
