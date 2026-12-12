package privatedoc

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
)

func checkDetached(pass *analysis.Pass, file *ast.File) {
	held := heldComments(pass.Fset, file)
	containers := containersOf(file)
	for _, group := range file.Comments {
		if held[group] || group.Pos() < file.Name.End() {
			continue
		}
		// The innermost container is the one that starts last; the file, the
		// first, holds every comment after the package clause.
		in := containers[0]
		for _, c := range containers[1:] {
			if c.from > in.from && c.from < group.Pos() && group.End() <= c.to {
				in = c
			}
		}
		// Inside a member, as in a function body or a literal, a comment is
		// not a declaration's.
		if slices.ContainsFunc(in.members, func(m member) bool {
			return m.node.Pos() <= group.Pos() && group.End() <= m.node.End()
		}) {
			continue
		}
		private := in.private
		if len(in.members) > 0 {
			next := slices.IndexFunc(in.members, func(m member) bool { return m.node.Pos() >= group.End() })
			if next < 0 {
				next = len(in.members) - 1
			}
			private = in.members[next].private
		}
		if private {
			report(pass, group)
		}
	}
}

func heldComments(fset *token.FileSet, file *ast.File) map[*ast.CommentGroup]bool {
	held := map[*ast.CommentGroup]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			held[d.Doc], held[trailing(fset, file, d)] = true, true
		case *ast.GenDecl:
			held[d.Doc] = true
		case *ast.ImportSpec:
			held[d.Doc], held[d.Comment] = true, true
		case *ast.TypeSpec:
			held[d.Doc], held[d.Comment] = true, true
		case *ast.ValueSpec:
			held[d.Doc], held[d.Comment] = true, true
		case *ast.Field:
			held[d.Doc], held[d.Comment] = true, true
		}
		return true
	})
	return held
}

type member struct {
	node    ast.Node
	private bool
}
