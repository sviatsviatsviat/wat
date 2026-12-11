package settings

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Decode merges table over the value that s points at and validates the
// result. s holds the defaults on entry, and a key that table omits keeps its
// default; an array in table replaces the default array, and each of its
// elements starts from zero values. path names the table in the configuration,
// such as "files.size", and prefixes the key of each error.
//
// table is a JSON object, or empty for a table the file omits. A null value, at
// any depth, is the error "<path>.<key>: must not be null". An unknown key
// is the error "unknown key <path>.<key>", a value of the wrong type
// "<path>.<key>: want <type>, got <type>", and, only for a value that decoded,
// each error of its Validate method, which s may have, is
// "<path>.<key>: <message>". A decode problem stops the decoding of the table
// at the first one and skips Validate, which would judge a half-merged value.
func Decode(path string, table jsontext.Value, s any) error {
	if len(table) > 0 {
		if err := rejectNull(path, table); err != nil {
			return err
		}
		if err := json.Unmarshal(table, s, json.RejectUnknownMembers(true)); err != nil {
			return decodeError(path, err)
		}
	}
	if v, ok := s.(interface{ Validate() error }); ok {
		return Field(path, v.Validate())
	}
	return nil
}

// rejectNull returns the error "<path>.<key>: must not be null" for the first
// null in table, at any depth, because json.Unmarshal stores a null as the
// zero value: an empty list of globs, which switches a guard off, would pass
// for a typo. A syntax error is left to json.Unmarshal to report.
func rejectNull(path string, table jsontext.Value) error {
	dec := jsontext.NewDecoder(bytes.NewReader(table))
	for {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil
		}
		if tok.Kind() == 'n' {
			return fmt.Errorf("%s: must not be null", dotted(path, dec.StackPointer()))
		}
	}
}

// decodeError describes a problem of decoding into the table at path in the
// terms of the configuration file: a dotted key path whose array indexes count
// from 1.
func decodeError(path string, err error) error {
	var semantic *json.SemanticError
	if !errors.As(err, &semantic) {
		return fmt.Errorf("%s: %w", path, err)
	}
	key := dotted(path, semantic.JSONPointer)
	if errors.Is(err, json.ErrUnknownName) {
		return fmt.Errorf("unknown key %s", key)
	}
	if semantic.GoType == nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	want, ok := goKinds[semantic.GoType.Kind()]
	if !ok {
		return fmt.Errorf("%s: %w", key, err)
	}
	return fmt.Errorf("%s: want %s, got %s", key, want, DescribeKind(semantic.JSONKind))
}

// Names of the JSON types in error messages.
const (
	anInteger = "an integer"
	anArray   = "an array"
	anObject  = "an object"
)

// goKinds names the type of the settings value that a JSON value of another
// type was decoded into.
var goKinds = map[reflect.Kind]string{
	reflect.Bool:   "a boolean",
	reflect.Int:    anInteger,
	reflect.Int8:   anInteger,
	reflect.Int16:  anInteger,
	reflect.Int32:  anInteger,
	reflect.Int64:  anInteger,
	reflect.Uint:   anInteger,
	reflect.Uint8:  anInteger,
	reflect.Uint16: anInteger,
	reflect.Uint32: anInteger,
	reflect.Uint64: anInteger,
	reflect.String: "a string",
	reflect.Slice:  anArray,
	reflect.Array:  anArray,
	reflect.Struct: anObject,
	reflect.Map:    anObject,
}

// DescribeKind names the type of a JSON value for an error message, such as
// "an object" or "a string".
func DescribeKind(k jsontext.Kind) string {
	switch k {
	case '"':
		return "a string"
	case '0':
		return "a number"
	case 't', 'f':
		return "a boolean"
	case 'n':
		return "null"
	case '{':
		return anObject
	case '[':
		return anArray
	}
	return "a value"
}

// dotted returns path followed by the key that pointer names, with a dot
// before each member name and an index counted from 1 in brackets after the
// array it indexes: "files.size.config[1].glob".
func dotted(path string, pointer jsontext.Pointer) string {
	var b strings.Builder
	b.WriteString(path)
	for token := range pointer.Tokens() {
		if n, err := strconv.Atoi(token); err == nil {
			fmt.Fprintf(&b, "[%d]", n+1)
			continue
		}
		b.WriteByte('.')
		b.WriteString(token)
	}
	return b.String()
}
