package deadexport

import (
	"fmt"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/load"
)

// Find loads every package of the module in dir, without its test files, and
// returns its findings ordered by file and line. A package that does not type
// check is an error, because its uses would be missing. Nothing is reported in
// a skipped directory, relative to dir with "/" separators, or below it; the
// uses its code makes still count. A skip that matches no package is an error.
func Find(dir string, skip ...string) ([]Finding, error) {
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

func compare(a, b Finding) int { return load.ComparePositions(a.Pos, b.Pos) }

func sortFindings(f []Finding) { slices.SortFunc(f, compare) }

const packageKind = "package"

func newScan(pkgs []*packages.Package) *scan {
	return &scan{fset: pkgs[0].Fset, names: map[token.Pos]Finding{}, own: map[token.Pos][]span{}}
}

// span is a stretch of source whose references to a name do not use it.
type span struct{ from, to token.Pos }
