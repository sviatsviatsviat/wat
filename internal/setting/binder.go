package setting

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type mode int

const (
	modeDefaults mode = iota
	modeRead
	modeWrite
)

// Binder is what a Settings value's Bind method declares its keys on. It is
// created by New, Defaults, Read and Write, never directly, and is valid only
// during the Bind call it is passed to.
type Binder struct {
	mode mode
	// path is the full path of the table being bound in the configuration
	// file, empty at its root.
	path string
	// table holds the keys of the table in read mode; seen records which of
	// them Bind bound.
	table map[string]any
	seen  map[string]bool
	// doc collects the keys in write mode. element is true for the table of an
	// element of an array of tables.
	doc     *Doc
	element bool
	errs    *[]error
}

// kind is what one value type needs, besides its pointer, to be bound.
type kind[T any] struct {
	// want names the type in an error, as "an integer".
	want string
	// conv returns the value of a parsed raw value, or false when raw has the
	// wrong type.
	conv func(raw any) (T, bool)
	// same reports whether two values are equal.
	same func(a, b T) bool
	// copy returns a value that shares no memory with v.
	copy func(v T) T
	// value returns what a Doc entry holds for v.
	value func(v T) any
}

var (
	intKind = kind[int64]{
		want:  "an integer",
		conv:  func(raw any) (int64, bool) { v, ok := raw.(int64); return v, ok },
		same:  func(a, b int64) bool { return a == b },
		copy:  func(v int64) int64 { return v },
		value: func(v int64) any { return v },
	}
	boolKind = kind[bool]{
		want:  "a boolean",
		conv:  func(raw any) (bool, bool) { v, ok := raw.(bool); return v, ok },
		same:  func(a, b bool) bool { return a == b },
		copy:  func(v bool) bool { return v },
		value: func(v bool) any { return v },
	}
	stringKind = kind[string]{
		want:  "a string",
		conv:  func(raw any) (string, bool) { v, ok := raw.(string); return v, ok },
		same:  func(a, b string) bool { return a == b },
		copy:  func(v string) string { return v },
		value: func(v string) any { return v },
	}
	stringsKind = kind[[]string]{
		want: "an array of strings",
		conv: stringsOf,
		same: slices.Equal[[]string],
		copy: slices.Clone[[]string],
		value: func(v []string) any {
			if v == nil {
				return []string{}
			}
			return slices.Clone(v)
		},
	}
)

func stringsOf(raw any) ([]string, bool) {
	switch v := raw.(type) {
	case []string:
		return slices.Clone(v), true
	case []any:
		out := make([]string, len(v))
		for i, e := range v {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out[i] = s
		}
		return out, true
	}
	return nil, false
}

// Int binds key to p as an integer. A missing key gets def. In an element of
// an array of tables that is written, a key equal to def is left out, so def
// also says what a missing key means there. Each of checks may reject the
// value, a missing key's def included, with an error whose message completes
// "<path>: ", such as AtLeast.
func (b *Binder) Int(key string, p *int64, def int64, doc string, checks ...func(int64) error) {
	bindValue(b, key, p, def, doc, intKind, checks)
}

// Bool binds key to p as a boolean. A missing key gets def.
func (b *Binder) Bool(key string, p *bool, def bool, doc string) {
	bindValue[bool](b, key, p, def, doc, boolKind, nil)
}

// String binds key to p as a string. A missing key gets def. Each of checks
// may reject the value, as for Int.
func (b *Binder) String(key string, p *string, def, doc string, checks ...func(string) error) {
	bindValue(b, key, p, def, doc, stringKind, checks)
}

// Strings binds key to p as an array of strings. A missing key gets a copy of
// def, which may be nil. Each of
// checks runs for every element and may reject it, as for Int.
func (b *Binder) Strings(key string, p *[]string, def []string, doc string, checks ...func(string) error) {
	all := func(v []string) error {
		var errs []error
		for _, s := range v {
			for _, c := range checks {
				if err := c(s); err != nil {
					errs = append(errs, err)
				}
			}
		}
		return errors.Join(errs...)
	}
	bindValue(b, key, p, def, doc, stringsKind, []func([]string) error{all})
}

// Enum binds key to p as a string that is one of allowed. A missing key gets
// def, which must be one of them.
func (b *Binder) Enum(key string, p *string, def, doc string, allowed ...string) {
	b.String(key, p, def, doc, func(v string) error {
		if slices.Contains(allowed, v) {
			return nil
		}
		quoted := make([]string, len(allowed))
		for i, a := range allowed {
			quoted[i] = fmt.Sprintf("%q", a)
		}
		list := strings.Join(quoted, ", ")
		if n := len(quoted); n > 1 {
			list = strings.Join(quoted[:n-1], ", ") + " or " + quoted[n-1]
		}
		return fmt.Errorf("must be %s, not %q", list, v)
	})
}

func bindValue[T any](b *Binder, key string, p *T, def T, doc string, k kind[T], checks []func(T) error) {
	switch b.mode {
	case modeDefaults:
		*p = k.copy(def)
	case modeRead:
		b.seen[key] = true
		v := def
		if raw, present := b.table[key]; present {
			var ok bool
			if v, ok = k.conv(raw); !ok {
				b.fail(key, fmt.Errorf("want %s, got %s", k.want, Describe(raw)))
				*p = k.copy(def)
				return
			}
		}
		// A key that the table omits is checked at its default too, so that a
		// key with no valid default, such as a glob, is required.
		for _, c := range checks {
			if err := c(v); err != nil {
				b.fail(key, err)
			}
		}
		*p = k.copy(v)
	case modeWrite:
		if b.element && k.same(*p, def) {
			return
		}
		b.doc.Entries = append(b.doc.Entries, Entry{Key: key, Doc: doc, Value: k.value(*p)})
	}
}

// Tables binds key to p as an array of tables, written as [[<table>.key]]. A
// missing key gets a copy of def. bind declares the keys of one element, with
// the same rules as Bind, and runs for each element; when an element is
// written, a key at its default is left out of it. An array of tables cannot
// be written inside an element.
func Tables[E any](b *Binder, key string, p *[]E, def []E, doc string, bind func(*Binder, *E)) {
	switch b.mode {
	case modeDefaults:
		*p = slices.Clone(def)
	case modeRead:
		readTables(b, key, p, def, bind)
	case modeWrite:
		writeTables(b, key, p, doc, bind)
	}
}

func readTables[E any](b *Binder, key string, p *[]E, def []E, bind func(*Binder, *E)) {
	b.seen[key] = true
	raw, ok := b.table[key]
	if !ok {
		*p = slices.Clone(def)
		return
	}
	tables, ok := tablesOf(raw)
	if !ok {
		b.fail(key, fmt.Errorf("want an array of tables, got %s", Describe(raw)))
		*p = slices.Clone(def)
		return
	}
	out := make([]E, 0, len(tables))
	for i, t := range tables {
		var e E
		c := &Binder{mode: modeRead, path: fmt.Sprintf("%s[%d]", b.join(key), i+1), table: t, seen: map[string]bool{}, errs: b.errs}
		bind(c, &e)
		c.finish()
		out = append(out, e)
	}
	*p = out
}

func writeTables[E any](b *Binder, key string, p *[]E, doc string, bind func(*Binder, *E)) {
	switch {
	case b.element:
		b.fail(key, errors.New("an array of tables cannot be written inside another"))
	case len(*p) == 0:
		b.doc.Entries = append(b.doc.Entries, Entry{Key: key, Doc: doc, Value: []any{}})
	default:
		arr := Array{Key: key, Doc: doc}
		for i := range *p {
			c := &Binder{mode: modeWrite, doc: &Doc{}, element: true, errs: b.errs, path: fmt.Sprintf("%s[%d]", b.join(key), i+1)}
			bind(c, &(*p)[i])
			arr.Elems = append(arr.Elems, *c.doc)
		}
		b.doc.Arrays = append(b.doc.Arrays, arr)
	}
}

// Check runs check in read mode, after the bindings it depends on, for a rule
// that involves several keys. A non-nil error is reported with the path of the
// table, and each error that an errors.Join error holds is reported on its own.
// Check does nothing in the other modes.
func (b *Binder) Check(check func() error) {
	if b.mode == modeRead {
		b.fail("", check())
	}
}

// finish reports each key of the table that Bind did not bind.
func (b *Binder) finish() {
	for _, k := range slices.Sorted(maps.Keys(b.table)) {
		if !b.seen[k] {
			*b.errs = append(*b.errs, fmt.Errorf("unknown key %s", b.join(k)))
		}
	}
}

// join returns the full path of key in the table.
func (b *Binder) join(key string) string {
	switch {
	case b.path == "":
		return key
	case key == "":
		return b.path
	}
	return b.path + "." + key
}

// fail records err, which is nil for no error, at the path of key. An error
// that joins several is recorded as each of them.
func (b *Binder) fail(key string, err error) {
	if err == nil {
		return
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			b.fail(key, e)
		}
		return
	}
	if path := b.join(key); path != "" {
		err = fmt.Errorf("%s: %w", path, err)
	}
	*b.errs = append(*b.errs, err)
}

// tablesOf returns the tables of an array of tables as a TOML decoder yields it,
// either as such or as a mixed array.
func tablesOf(raw any) ([]map[string]any, bool) {
	switch v := raw.(type) {
	case []map[string]any:
		return v, true
	case []any:
		out := make([]map[string]any, len(v))
		for i, e := range v {
			t, ok := asTable(e)
			if !ok {
				return nil, false
			}
			out[i] = t
		}
		return out, true
	}
	return nil, false
}

func asTable(raw any) (map[string]any, bool) {
	switch v := raw.(type) {
	case map[string]any:
		return v, true
	case Table:
		return v, true
	}
	return nil, false
}

// Describe names the type of a parsed value, such as "a table" or "an
// integer", for an error message. A type that a TOML decoder does not yield is
// named by its Go type.
func Describe(raw any) string {
	switch raw.(type) {
	case int64:
		return "an integer"
	case float64:
		return "a float"
	case string:
		return "a string"
	case bool:
		return "a boolean"
	case map[string]any, Table:
		return "a table"
	case []any, []string, []map[string]any:
		return "an array"
	}
	return fmt.Sprintf("%T", raw)
}
