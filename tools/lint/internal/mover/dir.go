package mover

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Dir is the parsed Go files of one directory.
type Dir struct {
	path   string
	fset   *token.FileSet
	files  []*parsedFile
	byName map[string]*parsedFile
	byAST  map[*ast.File]*parsedFile
}

func (d *Dir) add(name string) error {
	full := filepath.Join(d.path, name)
	src, err := os.ReadFile(filepath.Clean(full))
	if err != nil {
		return err
	}
	f, err := parser.ParseFile(d.fset, full, src, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("%s does not parse: %w", full, err)
	}
	pf := &parsedFile{path: full, src: src, file: f, constrained: isConstrained(d.path, name, f),
		pkgEnd: d.fset.Position(f.Name.End()).Offset}
	d.files = append(d.files, pf)
	d.byName[name] = pf
	d.byAST[f] = pf
	return nil
}

// Packages splits the files by package name, as the compiler would see a
// package and its external test package.
func (d *Dir) Packages() [][]*ast.File {
	var names []string
	byPkg := map[string][]*ast.File{}
	for _, pf := range d.files {
		n := pf.file.Name.Name
		if _, ok := byPkg[n]; !ok {
			names = append(names, n)
		}
		byPkg[n] = append(byPkg[n], pf.file)
	}
	out := make([][]*ast.File, 0, len(names))
	for _, n := range names {
		out = append(out, byPkg[n])
	}
	return out
}

// FileSet is the file set of the positions in the syntax trees of the files.
func (d *Dir) FileSet() *token.FileSet { return d.fset }

// Position renders pos as file:line:column.
func (d *Dir) Position(pos token.Pos) string {
	p := d.fset.Position(pos)
	return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)
}

// MoveAt is the move to target of the package-level declaration of the file
// name whose name starts at the byte offset, with the position of that name. It
// is false when no declaration is there. A const group is moved as a whole when
// wholeGroup is set.
func (d *Dir) MoveAt(name string, offset int, target string, wholeGroup bool) (Move, token.Pos, bool) {
	pf := d.byName[name]
	if pf == nil {
		return Move{}, token.NoPos, false
	}
	at := func(id *ast.Ident) bool { return d.fset.Position(id.Pos()).Offset == offset }
	for _, decl := range pf.file.Decls {
		m := Move{File: pf.file, Target: target}
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if at(decl.Name) {
				m.Func = decl
				return m, decl.Name.Pos(), true
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				id := specName(spec)
				if id == nil || !at(id) {
					continue
				}
				m.Gen = decl
				if !wholeGroup {
					m.Spec = spec
				}
				return m, id.Pos(), true
			}
		}
	}
	return Move{}, token.NoPos, false
}

// specName is the first name a type, const or var spec declares, nil for an
// import.
func specName(spec ast.Spec) *ast.Ident {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		return spec.Name
	case *ast.ValueSpec:
		return spec.Names[0]
	}
	return nil
}

// isConstrained reports whether the file is built only on some platforms or
// with some tags, which the fix does not reason about.
func isConstrained(dir, name string, f *ast.File) bool {
	for _, cg := range f.Comments {
		if cg.Pos() >= f.Package {
			break
		}
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:build") || strings.HasPrefix(c.Text, "// +build") {
				return true
			}
		}
	}
	var matches []bool
	for _, goos := range []string{"linux", "windows", "darwin"} {
		for _, goarch := range []string{"amd64", "arm64", "386"} {
			ctx := build.Default
			ctx.GOOS, ctx.GOARCH = goos, goarch
			ok, err := ctx.MatchFile(dir, name)
			matches = append(matches, ok && err == nil)
		}
	}
	return slices.Contains(matches, true) && slices.Contains(matches, false)
}
