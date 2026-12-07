package setting

import (
	"fmt"
	"slices"
)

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
