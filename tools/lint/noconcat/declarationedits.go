package noconcat

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// declarationEdits rewrites stmt if it declares v alone.
func declarationEdits(pass *analysis.Pass, file *ast.File, stmt ast.Stmt, v types.Object, pkg string) ([]analysis.TextEdit, bool) {
	var id *ast.Ident
	var init, typ ast.Expr
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			id, _ = s.Lhs[0].(*ast.Ident)
			init = s.Rhs[0]
		}
	case *ast.DeclStmt:
		decl, ok := s.Decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR || decl.Lparen.IsValid() {
			return nil, false
		}
		spec := decl.Specs[0].(*ast.ValueSpec)
		if len(spec.Names) == 1 {
			id, typ = spec.Names[0], spec.Type
			if len(spec.Values) == 1 {
				init = spec.Values[0]
			}
		}
	}
	if id == nil || pass.TypesInfo.Defs[id] != v {
		return nil, false
	}
	builder := fmt.Sprintf("var %s %s.Builder", v.Name(), pkg)
	switch {
	case init == nil:
		return []analysis.TextEdit{replace(typ.Pos(), typ.End(), fmt.Sprintf("%s.Builder", pkg))}, true
	case hasComment(file, stmt.Pos(), init.Pos()):
		return nil, false
	case isEmpty(pass, init):
		return []analysis.TextEdit{replace(stmt.Pos(), stmt.End(), builder)}, true
	default:
		return []analysis.TextEdit{
			replace(stmt.Pos(), init.Pos(), fmt.Sprintf("%s\n%s.WriteString(", builder, v.Name())),
			insert(init.End(), ")"),
		}, true
	}
}

// isEmpty reports whether e is the constant "".
func isEmpty(pass *analysis.Pass, e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && pass.TypesInfo.Types[lit].Value.ExactString() == `""`
}
