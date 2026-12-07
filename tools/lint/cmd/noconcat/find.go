package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/load"
	"github.com/sviatsviatsviat/wat/tools/lint/noconcat"
)

// find returns the findings of the module in dir, in position order.
func find(dir string) ([]finding, error) {
	pkgs, err := packages.Load(&packages.Config{Dir: dir, Mode: packages.LoadAllSyntax, Tests: true}, "./...")
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, p := range pkgs {
		for _, e := range p.Errors {
			errs = append(errs, e)
		}
	}
	if len(pkgs) == 0 || len(errs) > 0 {
		return nil, fmt.Errorf("cannot load %s: %w", dir, errors.Join(errs...))
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{noconcat.Analyzer}, pkgs, nil)
	if err != nil {
		return nil, err
	}
	var out []finding
	// A package with tests is loaded with and without them, so a finding of a
	// non-test file comes twice.
	seen := map[string]bool{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			return nil, action.Err
		}
		generated := generatedFiles(action.Package)
		for _, d := range action.Diagnostics {
			f := newFinding(action.Package.Fset, d)
			if key := f.String(); !seen[key] && !generated[f.pos.Filename] {
				seen[key] = true
				out = append(out, f)
			}
		}
	}
	slices.SortFunc(out, func(a, b finding) int { return load.ComparePositions(a.pos, b.pos) })
	return out, nil
}

func generatedFiles(p *packages.Package) map[string]bool {
	out := map[string]bool{}
	for _, file := range p.Syntax {
		if ast.IsGenerated(file) {
			out[p.Fset.Position(file.Pos()).Filename] = true
		}
	}
	return out
}

func newFinding(fset *token.FileSet, d analysis.Diagnostic) finding {
	f := finding{pos: fset.Position(d.Pos), message: d.Message}
	if len(d.SuggestedFixes) > 0 {
		for _, e := range d.SuggestedFixes[0].TextEdits {
			at := fset.Position(e.Pos)
			end := at.Offset
			if e.End.IsValid() {
				end = fset.Position(e.End).Offset
			}
			f.edits = append(f.edits, edit{path: at.Filename, start: at.Offset, end: end, text: string(e.NewText)})
		}
	}
	return f
}
