package cohesion

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/load"
)

// Find loads every package of the module in dir, without its test files, and
// returns its findings ordered by file and line.
func Find(dir string, limits Limits) ([]Finding, error) {
	pkgs, err := load.Module(dir)
	if err != nil {
		return nil, err
	}
	graphs := make([]*graph, len(pkgs))
	for i, p := range pkgs {
		graphs[i] = newGraph(p)
	}
	link(graphs)
	var out []Finding
	for _, g := range graphs {
		out = append(out, g.misplaced(g.units(limits))...)
		if !testSupport(g.pkg) {
			out = append(out, g.borrowed()...)
		}
	}
	slices.SortFunc(out, func(a, b Finding) int { return load.ComparePositions(a.Pos, b.Pos) })
	return out, nil
}

func testSupport(p *packages.Package) bool { return strings.HasSuffix(p.Name, "test") }

const funcKind = "func"

func newGraph(p *packages.Package) *graph {
	g := &graph{pkg: p, byPos: map[token.Pos]*node{}, structs: map[*node]bool{}}
	for _, f := range p.Syntax {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				g.addFunc(d, ast.IsGenerated(f))
			case *ast.GenDecl:
				g.addGen(d, ast.IsGenerated(f))
			}
		}
	}
	return g
}

// user is a declaration of another package that uses a node.
type user struct {
	// at is where the declaration starts, which tells apart declarations of the
	// same name in packages of the same name.
	at        token.Pos
	name, pkg string
	isFunc    bool
}
