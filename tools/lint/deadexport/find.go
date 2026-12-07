package deadexport

import (
	"cmp"
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
	packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

// Find loads every package of the module in dir, without its test files, and
// returns its findings ordered by file and line. A package that does not type
// check is an error, because its uses would be missing. Nothing is reported in
// a skipped directory, relative to dir with "/" separators, or below it; the
// uses its code makes still count. A skip that matches no package is an error.
func Find(dir string, skip ...string) ([]Finding, error) {
	pkgs, err := packages.Load(&packages.Config{Dir: dir, Mode: loadMode}, "./...")
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, errors.New("no packages in " + dir)
	}
	var errs []error
	var checked []*packages.Package
	for _, p := range pkgs {
		for _, e := range p.Errors {
			errs = append(errs, e)
		}
		if !strings.HasSuffix(p.Name, "test") {
			checked = append(checked, p)
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	s := newScan(checked)
	for _, p := range checked {
		s.declare(p)
	}
	for _, p := range checked {
		s.references(p)
	}
	s.interfaceUses(checked)
	out := append(s.findings(), unimported(s.fset, checked)...)
	out, err = filter(out, dir, checked, skip)
	if err != nil {
		return nil, err
	}
	sortFindings(out)
	return out, nil
}

// filter drops the findings in the skipped directories. A skip that holds no
// package is stale, and an exemption must not outlive its reason.
func filter(findings []Finding, dir string, pkgs []*packages.Package, skip []string) ([]Finding, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for _, s := range skip {
		prefix := filepath.Join(root, filepath.FromSlash(s)) + string(filepath.Separator)
		if !slices.ContainsFunc(pkgs, func(p *packages.Package) bool {
			return len(p.GoFiles) > 0 && strings.HasPrefix(p.GoFiles[0], prefix)
		}) {
			return nil, fmt.Errorf("skip %s: no package there", s)
		}
		findings = slices.DeleteFunc(findings, func(f Finding) bool {
			return strings.HasPrefix(f.Pos.Filename, prefix)
		})
	}
	return findings, nil
}

// unimported reports the packages with declarations that no other package
// imports: their names use each other and so would pass.
func unimported(fset *token.FileSet, pkgs []*packages.Package) []Finding {
	imported := map[string]bool{}
	for _, p := range pkgs {
		for path := range p.Imports {
			imported[path] = true
		}
	}
	var out []Finding
	for _, p := range pkgs {
		if p.Name != "main" && !imported[p.PkgPath] && p.Types.Scope().Len() > 0 {
			out = append(out, Finding{Pos: fset.Position(p.Syntax[0].Name.Pos()), Kind: packageKind, Name: p.Name})
		}
	}
	return out
}

func compare(a, b Finding) int {
	return cmp.Or(
		cmp.Compare(a.Pos.Filename, b.Pos.Filename),
		cmp.Compare(a.Pos.Line, b.Pos.Line),
		cmp.Compare(a.Pos.Column, b.Pos.Column),
	)
}

func sortFindings(f []Finding) { slices.SortFunc(f, compare) }

// origin returns the generic declaration of an instantiated func or field.
func origin(o types.Object) types.Object {
	switch v := o.(type) {
	case *types.Func:
		return v.Origin()
	case *types.Var:
		return v.Origin()
	}
	return o
}

// kind names what o declares, or is empty when o is not a name to report.
func kind(o types.Object) string {
	packageLevel := o.Pkg() != nil && o.Parent() == o.Pkg().Scope()
	switch v := o.(type) {
	case *types.Func:
		if v.Signature().Recv() != nil {
			return "method"
		}
		return "func"
	case *types.TypeName:
		if _, param := v.Type().(*types.TypeParam); !param {
			return "type"
		}
	case *types.Const:
		if packageLevel {
			return "const"
		}
	case *types.Var:
		if v.IsField() && !v.Embedded() {
			return "field"
		}
		if packageLevel {
			return "var"
		}
	}
	return ""
}

// within reports whether pos lies in one of the spans.
func within(spans []span, pos token.Pos) bool {
	return slices.ContainsFunc(spans, func(s span) bool { return s.from <= pos && pos < s.to })
}
