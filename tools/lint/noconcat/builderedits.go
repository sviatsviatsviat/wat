package noconcat

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// builderEdits turns the local string variable v into a strings.Builder: its
// declaration, its appends and its reads. It returns false unless v is declared
// in a block as a plain string and every write to it appends at the end. The
// edits only insert around the appended expressions, so the chains and builder
// calls this exposes are fixed on the next run.
func builderEdits(pass *analysis.Pass, file *ast.File, v types.Object) ([]analysis.TextEdit, bool) {
	if !types.Identical(v.Type(), types.Typ[types.String]) {
		return nil, false
	}
	name, edits, ok := importName(pass, file, v.Pos(), "strings")
	if !ok {
		return nil, false
	}
	declared := false
	// The operands that an append reads v with, which the append's edit drops.
	dropped := map[*ast.Ident]bool{}
	ast.PreorderStack(file, nil, func(n ast.Node, stack []ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt, *ast.DeclStmt:
			if e, found := declarationEdits(pass, file, n.(ast.Stmt), v, name); found {
				declared = inBlock(stack)
				edits = append(edits, e...)
			}
		case *ast.Ident:
			if pass.TypesInfo.Uses[n] != v || dropped[n] {
				return true
			}
			switch parent := parentOf(stack).(type) {
			case *ast.AssignStmt:
				if slices.Contains(parent.Lhs, ast.Expr(n)) {
					e, first, appends := appendEdits(pass, file, parent, v)
					ok = ok && appends
					edits = append(edits, e...)
					if first != nil {
						dropped[first] = true
					}
					return true
				}
			case *ast.UnaryExpr:
				ok = ok && parent.Op != token.AND
			case *ast.RangeStmt:
				ok = ok && parent.Key != ast.Expr(n) && parent.Value != ast.Expr(n)
			}
			edits = append(edits, insert(n.End(), ".String()"))
		}
		return true
	})
	return edits, ok && declared
}

// inBlock reports whether the statement under the top of stack is one of a
// list, where two statements can take the place of one.
func inBlock(stack []ast.Node) bool {
	switch parentOf(stack).(type) {
	case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
		return true
	default:
		return false
	}
}

// appendEdits rewrites assign, which writes to v, into a call of WriteString.
// It returns the operand v that the rewrite drops, if assign has one, and
// false when assign does anything but append other text to v.
func appendEdits(pass *analysis.Pass, file *ast.File, assign *ast.AssignStmt, v types.Object) ([]analysis.TextEdit, *ast.Ident, bool) {
	if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil, nil, false
	}
	appended := assign.Rhs[0]
	var first *ast.Ident
	reads := func(root ast.Node) int {
		count := 0
		ast.Inspect(root, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == v {
				count++
			}
			return true
		})
		return count
	}
	switch assign.Tok {
	case token.ADD_ASSIGN:
		if reads(appended) != 0 {
			return nil, nil, false
		}
	case token.ASSIGN:
		// s = s + a + b parses as ((s + a) + b): find the leftmost addition.
		add, ok := appended.(*ast.BinaryExpr)
		for ok && add.Op == token.ADD {
			inner, more := add.X.(*ast.BinaryExpr)
			if !more {
				break
			}
			add = inner
		}
		if !ok || add.Op != token.ADD {
			return nil, nil, false
		}
		first, ok = add.X.(*ast.Ident)
		if !ok || pass.TypesInfo.Uses[first] != v || reads(appended) != 1 {
			return nil, nil, false
		}
		appended = add.Y
	default:
		return nil, nil, false
	}
	if hasComment(file, assign.Pos(), appended.Pos()) {
		return nil, nil, false
	}
	return []analysis.TextEdit{
		replace(assign.Pos(), appended.Pos(), fmt.Sprintf("%s.WriteString(", v.Name())),
		insert(assign.End(), ")"),
	}, first, true
}
