package mover

import (
	"os"
	"slices"
)

// result is the new state of one file a pass touches.
type result struct {
	content []byte
	remove  bool
}

// apply computes the new content of every file the plan touches, then writes
// them all, so a failure while computing leaves the tree as it was.
func apply(p *Plan) error {
	paths := map[string]bool{}
	for path := range p.removals {
		paths[path] = true
	}
	for path := range p.chunks {
		paths[path] = true
	}
	results := map[string]result{}
	for _, path := range sorted(paths) {
		r, err := assemble(p, path)
		if err != nil {
			return err
		}
		results[path] = r
	}
	for _, path := range sorted(results) {
		if err := write(path, p.files[path], results[path]); err != nil {
			return err
		}
	}
	return nil
}

func write(path string, existing *parsedFile, r result) error {
	if r.remove {
		return os.Remove(path)
	}
	mode := os.FileMode(0o644)
	if existing != nil {
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
	}
	return os.WriteFile(path, r.content, mode)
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
