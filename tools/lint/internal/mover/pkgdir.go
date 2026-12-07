package main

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

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
)

// pkgDir is the parsed Go files of one directory.
type pkgDir struct {
	path   string
	fset   *token.FileSet
	files  []*parsedFile
	byName map[string]*parsedFile
	byAST  map[*ast.File]*parsedFile
}

func loadDir(path string) (*pkgDir, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	d := &pkgDir{
		path:   path,
		fset:   token.NewFileSet(),
		byName: map[string]*parsedFile{},
		byAST:  map[*ast.File]*parsedFile{},
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if err := d.add(e.Name()); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func (d *pkgDir) add(name string) error {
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

// groups splits the files by package name, as the compiler would see a package
// and its external test package.
func (d *pkgDir) groups() [][]*ast.File {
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

// findings is the detection over every package of the directory.
func (d *pkgDir) findings() []classfile.Finding {
	var out []classfile.Finding
	for _, g := range d.groups() {
		out = append(out, classfile.Detect(d.fset, g)...)
	}
	return out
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
