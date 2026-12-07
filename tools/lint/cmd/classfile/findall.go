package main

import (
	"fmt"
	"go/token"
	"slices"
)

// findAll returns the findings of every directory as file:line:column:
// message lines.
func findAll(dirs []string) ([]string, error) {
	var out []string
	for _, path := range dirs {
		d, err := loadDir(path)
		if err != nil {
			return nil, err
		}
		for _, f := range d.findings() {
			out = append(out, fmt.Sprintf("%s: %s", position(d.fset, f.Pos), f.Message))
		}
	}
	return out, nil
}

func position(fset *token.FileSet, pos token.Pos) string {
	p := fset.Position(pos)
	return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)
}

// sorted returns a sorted copy of the keys of m.
func sorted[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
