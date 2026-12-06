package config

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// option is one exported field of a check's options struct.
type option struct {
	// key is the TOML key, from the toml tag or else the field name.
	key string
	// doc is the doc tag: the one-line description wat init writes.
	doc string
	// value is the field's default.
	value any
}

// optionsOf returns the options of the defaults that c.Options returns, in
// field order. It is nil for a check without Options and an error when the
// defaults are not a pointer to a struct, which is a bug of the module.
func optionsOf(c checksapi.Check) ([]option, error) {
	if c.Options == nil {
		return nil, nil
	}
	v := reflect.ValueOf(c.Options())
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("check %s: Options must return a pointer to a struct, got %T", c.Name, v.Interface())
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

// OptionLines returns the TOML that wat init writes in c's table after
// enabled: for each option of c, in field order, its doc as a comment line and
// the key at its default. It is empty for a check without Options. The error
// is non-nil when c.Options does not return a pointer to a struct or a default
// cannot be encoded.
func OptionLines(c checksapi.Check) (string, error) {
	opts, err := optionsOf(c)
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
			return "", fmt.Errorf("check %s: encode option %s: %w", c.Name, o.key, err)
		}
		b.Write(line.Bytes())
	}
	return b.String(), nil
}
