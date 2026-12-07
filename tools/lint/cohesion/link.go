package cohesion

import (
	"go/ast"
	"go/types"
)

// link records the uses of every package, in its own graph and in the graphs of
// the packages whose declarations it names.
func link(graphs []*graph) {
	all := map[*types.Package]*graph{}
	for _, g := range graphs {
		all[g.pkg.Types] = g
	}
	for _, g := range graphs {
		g.declarations(func(owner *node, name string, isFunc bool, syntax ast.Node) {
			called := callees(syntax)
			ast.Inspect(syntax, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				used := g.pkg.TypesInfo.Uses[id]
				if used == nil || used.Pkg() == nil || used.Parent() != used.Pkg().Scope() {
					return true
				}
				home := all[used.Pkg()]
				if home == nil {
					return true
				}
				target := home.byPos[used.Pos()]
				if target != nil && target.kind == funcKind && !called[id] {
					target.used = true
				}
				switch {
				case target == nil:
				case home == g:
					target.usedBy(owner)
				case !testSupport(g.pkg):
					target.used = true
					target.addOutside(user{at: syntax.Pos(), name: name, pkg: g.pkg.Name, isFunc: isFunc})
				}
				return true
			})
		})
	}
}

// callees is the names that syntax calls.
func callees(syntax ast.Node) map[*ast.Ident]bool {
	out := map[*ast.Ident]bool{}
	ast.Inspect(syntax, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fun := ast.Unparen(call.Fun)
		switch generic := fun.(type) {
		case *ast.IndexExpr:
			fun = generic.X
		case *ast.IndexListExpr:
			fun = generic.X
		}
		switch f := fun.(type) {
		case *ast.Ident:
			out[f] = true
		case *ast.SelectorExpr:
			out[f.Sel] = true
		}
		return true
	})
	return out
}
