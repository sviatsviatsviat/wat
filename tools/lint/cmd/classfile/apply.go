package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/imports"
)

// result is the new state of one file a pass touches.
type result struct {
	content []byte
	remove  bool
}

// apply computes the new content of every file the plan touches, then writes
// them all, so a failure while computing leaves the tree as it was.
func apply(p *plan) error {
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

// assemble cuts the moved declarations out of a file and appends the ones that
// arrive, then lets goimports fix the imports and the formatting.
func assemble(p *plan, path string) (result, error) {
	existing := p.files[path]
	var buf []byte
	if existing != nil {
		buf = slices.Clone(existing.src)
	}
	spans := p.removals[path]
	slices.SortFunc(spans, func(a, b span) int { return b.start - a.start })
	for _, s := range spans {
		buf = append(buf[:s.start], buf[s.end:]...)
	}
	chunks := p.chunks[path]
	if existing == nil {
		buf = fmt.Appendf(nil, "package %s\n", p.targets[path])
	}
	for _, c := range chunks {
		buf = append(buf, "\n\n"...)
		buf = append(buf, c.text...)
		buf = append(buf, '\n')
	}
	buf = withImports(buf, existing, chunks)
	out, err := imports.Process(path, buf, &imports.Options{Comments: true, TabIndent: true, TabWidth: 8})
	if err != nil {
		return result{}, fmt.Errorf("%s: %w", path, err)
	}
	return result{content: out, remove: emptied(out) && existing != nil}, nil
}

// withImports adds the imports of the chunks that the file does not have after
// its package clause; goimports then drops the ones nothing uses.
func withImports(buf []byte, existing *parsedFile, chunks []chunk) []byte {
	have := map[string]bool{}
	var add []string
	if existing != nil {
		for _, s := range existing.file.Imports {
			have[importLine(s)] = true
		}
	}
	for _, c := range chunks {
		for _, s := range c.imports {
			line := importLine(s)
			if s.Name != nil && s.Name.Name == "_" || have[line] {
				continue
			}
			have[line] = true
			add = append(add, line)
		}
	}
	if len(add) == 0 {
		return buf
	}
	block := "\n\nimport " + strings.Join(add, "\nimport ") + "\n"
	at := bytes.IndexByte(buf, '\n')
	if existing != nil {
		at = existing.pkgEnd
	}
	return slices.Concat(buf[:at], []byte(block), buf[at:])
}

func importLine(s *ast.ImportSpec) string {
	if s.Name != nil {
		return s.Name.Name + " " + s.Path.Value
	}
	return s.Path.Value
}

// emptied reports whether source declares nothing and has no comment.
func emptied(src []byte) bool {
	f, err := parser.ParseFile(token.NewFileSet(), "", src, parser.ParseComments)
	return err == nil && len(f.Decls) == 0 && len(f.Comments) == 0
}
