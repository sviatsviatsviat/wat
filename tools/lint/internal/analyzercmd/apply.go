package analyzercmd

import (
	"cmp"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
)

type edit struct {
	path       string
	start, end int
	text       string
}

func apply(findings []finding) (bool, error) {
	taken := map[string][]edit{}
	for _, f := range findings {
		if slices.ContainsFunc(f.edits, func(e edit) bool { return conflicts(e, taken[e.path]) }) {
			continue
		}
		for _, e := range f.edits {
			if !slices.Contains(taken[e.path], e) {
				taken[e.path] = append(taken[e.path], e)
			}
		}
	}
	for path, edits := range taken {
		if err := rewrite(path, edits); err != nil {
			return false, err
		}
	}
	return len(taken) > 0, nil
}

func conflicts(e edit, taken []edit) bool {
	return slices.ContainsFunc(taken, func(t edit) bool {
		return t != e && (e.start == t.start || e.start < t.end && t.start < e.end)
	})
}

func rewrite(path string, edits []edit) (err error) {
	// A root keeps the read and the write inside the file's directory.
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	name := filepath.Base(path)
	info, err := root.Stat(name)
	if err != nil {
		return err
	}
	src, err := root.ReadFile(name)
	if err != nil {
		return err
	}
	// From the end, so an edit does not move the offsets of the ones before it.
	slices.SortFunc(edits, func(a, b edit) int { return cmp.Compare(b.start, a.start) })
	for _, e := range edits {
		src = slices.Replace(src, e.start, e.end, []byte(e.text)...)
	}
	out, err := format.Source(src)
	if err != nil {
		return fmt.Errorf("a fix of %s does not parse: %w", path, err)
	}
	return root.WriteFile(name, out, info.Mode().Perm())
}
