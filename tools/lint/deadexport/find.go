package deadexport

import (
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/load"
)

// Find loads every package of the module in dir, without its test files, and
// returns its findings ordered by file and line. A package that does not type
// check is an error, because its uses would be missing.
func Find(dir string) ([]Finding, error) {
	pkgs, err := load.Module(dir)
	if err != nil {
		return nil, err
	}
	var checked []*packages.Package
	for _, p := range pkgs {
		if !strings.HasSuffix(p.Name, "test") {
			checked = append(checked, p)
		}
	}
	s := newScan(checked)
	for _, p := range checked {
		s.declare(p)
	}
	for _, p := range checked {
		s.references(p)
	}
	s.interfaceUses(checked)
	s.commands(checked)
	out := append(s.findings(), unimported(s.fset, checked)...)
	sortFindings(out)
	return out, nil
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

func compare(a, b Finding) int { return load.ComparePositions(a.Pos, b.Pos) }

func sortFindings(f []Finding) { slices.SortFunc(f, compare) }

const packageKind = "package"

func newScan(pkgs []*packages.Package) *scan {
	return &scan{fset: pkgs[0].Fset, names: map[token.Pos]Finding{}, own: map[token.Pos][]span{}}
}

// span is a stretch of source whose references to a name do not use it.
type span struct{ from, to token.Pos }
