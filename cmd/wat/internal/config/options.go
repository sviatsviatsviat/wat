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
	// typ is the field's type, which says what keys may appear below the key.
	typ reflect.Type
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
		out = append(out, option{key: key, doc: f.Tag.Get("doc"), value: v.Field(i).Interface(), typ: f.Type})
	}
	return out, nil
}

// OptionLines returns the TOML that wat init writes for the value that defaults
// returns, which is a check's Options or a module's Settings: for each exported
// field, in field order, its doc as a comment line and its key at its default.
// A field whose default is a non-empty array of tables is written after all the
// other keys, as one [[table.key]] block for each element with the element's
// keys, so table is the name of the table that the keys belong to, such as
// "hooks" or "checks.size". The field's doc is the comment before its first
// block. It is empty when defaults is nil. what names the function in an error,
// as "check size Options". The error is non-nil when defaults does not return a
// pointer to a struct or a default cannot be encoded, which includes a table
// and an array of tables whose elements hold tables: such a field must default
// to empty.
func OptionLines(what, table string, defaults func() any) (string, error) {
	opts, err := optionsOf(what, defaults)
	if err != nil {
		return "", err
	}
	var keys, blocks strings.Builder
	for _, o := range opts {
		var line bytes.Buffer
		if err := toml.NewEncoder(&line).Encode(map[string]any{o.key: o.value}); err != nil {
			return "", fmt.Errorf("%s: encode option %s: %w", what, o.key, err)
		}
		switch {
		case strings.HasPrefix(line.String(), "[["):
			if err := writeBlocks(&blocks, table+"."+o.key, o); err != nil {
				return "", fmt.Errorf("%s: option %s: %w", what, o.key, err)
			}
		case strings.HasPrefix(line.String(), "["):
			// A table encodes as a header, which would start a table of its own
			// below the owner's instead of setting a key.
			return "", fmt.Errorf("%s: option %s: a default that is a table cannot be written as a key", what, o.key)
		default:
			writeDoc(&keys, o.doc)
			keys.Write(line.Bytes())
		}
	}
	return keys.String() + blocks.String(), nil
}

// writeDoc writes doc as a comment line, or nothing when it is empty.
func writeDoc(b *strings.Builder, doc string) {
	if doc != "" {
		// A newline would end the comment and leave text that is not TOML.
		b.WriteString("# " + strings.Join(strings.Fields(doc), " ") + "\n")
	}
}

// writeBlocks writes the array of tables that o holds as a [[name]] block for
// each element, after a blank line, with o's doc before the first block. It
// fails when an element does not encode as plain keys.
func writeBlocks(b *strings.Builder, name string, o option) error {
	elems := reflect.ValueOf(o.value)
	for i := range elems.Len() {
		var body bytes.Buffer
		if err := toml.NewEncoder(&body).Encode(elems.Index(i).Interface()); err != nil {
			return fmt.Errorf("encode element %d: %w", i+1, err)
		}
		if strings.HasPrefix(body.String(), "[") || strings.Contains(body.String(), "\n[") {
			return fmt.Errorf("element %d holds a table, which cannot be written below its block", i+1)
		}
		b.WriteString("\n")
		if i == 0 {
			writeDoc(b, o.doc)
		}
		b.WriteString("[[" + name + "]]\n")
		b.Write(body.Bytes())
	}
	return nil
}

// hasKeyPath reports whether keys, the path below a value of type t that a file
// spells, can name a field of t: through a pointer or an element of an array or
// slice, and below a struct by the toml key of its fields. A map, an interface
// and a type that holds no keys accept any path, so that a decode error
// reports a value of the wrong shape. An empty path is always valid.
func hasKeyPath(t reflect.Type, keys []string) bool {
	if len(keys) == 0 {
		return true
	}
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		return hasKeyPath(t.Elem(), keys)
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			key, _, _ := strings.Cut(f.Tag.Get("toml"), ",")
			switch {
			case !f.IsExported() || key == "-":
			case f.Anonymous && key == "":
				if hasKeyPath(f.Type, keys) {
					return true
				}
			case key == "" && f.Name == keys[0], key == keys[0]:
				return hasKeyPath(f.Type, keys[1:])
			}
		}
		return false
	}
	return true
}
