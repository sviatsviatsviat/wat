package config

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"
)

// option is one exported field of an options struct: the defaults of a check's
// Options or of a module's Settings.
type option struct {
	// key is the TOML key, from the toml tag or else the field name.
	key string
	// doc is the doc tag: the one-line description wat init writes.
	doc string
	// value is the field's default.
	value any
}

// optionsOf returns the options of the value that defaults returns, in field
// order. It is nil when defaults is nil and an error when the value is not a
// pointer to a struct, which is a bug of the module. what names the function
// in the error, as "check size Options".
func optionsOf(what string, defaults func() any) ([]option, error) {
	if defaults == nil {
		return nil, nil
	}
	d := defaults()
	v := reflect.ValueOf(d)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("%s must return a pointer to a struct, got %T", what, d)
	}
	v = v.Elem()
	var out []option
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		key, _, _ := strings.Cut(f.Tag.Get("toml"), ",")
		if key == "-" {
			continue
		}
		if key == "" {
			key = f.Name
		}
		out = append(out, option{key: key, doc: f.Tag.Get("doc"), value: v.Field(i).Interface()})
	}
	return out, nil
}

// OptionLines returns the TOML that wat init writes for the value that defaults
// returns, which is a check's Options or a module's Settings: for each exported
// field, in field order, its doc as a comment line and its key at its default.
// It is empty when defaults is nil. what names the function in an error, as
// "check size Options". The error is non-nil when defaults does not return a
// pointer to a struct or a default cannot be encoded, which includes a table
// or a non-empty array of tables: such a field must default to empty.
func OptionLines(what string, defaults func() any) (string, error) {
	opts, err := optionsOf(what, defaults)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, o := range opts {
		if o.doc != "" {
			// A newline would end the comment and leave text that is not TOML.
			b.WriteString("# " + strings.Join(strings.Fields(o.doc), " ") + "\n")
		}
		var line bytes.Buffer
		if err := toml.NewEncoder(&line).Encode(map[string]any{o.key: o.value}); err != nil {
			return "", fmt.Errorf("%s: encode option %s: %w", what, o.key, err)
		}
		// A table or non-empty array of tables encodes as a header, which would
		// start a table of its own below the owner's instead of setting a key.
		if strings.HasPrefix(line.String(), "[") {
			return "", fmt.Errorf("%s: option %s: a default that is a table or a non-empty array of tables cannot be written as a key", what, o.key)
		}
		b.Write(line.Bytes())
	}
	return b.String(), nil
}
