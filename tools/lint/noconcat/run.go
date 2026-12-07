package noconcat

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"

	"golang.org/x/tools/go/analysis"
)

const appendMessage = "string appends to itself; build it with a strings.Builder"

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		checkChains(pass, file, checkAppends(pass, file))
	}
	return nil, nil
}

// parentOf returns the nearest node of stack that is not a parenthesis, or nil.
func parentOf(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		if _, ok := stack[i].(*ast.ParenExpr); !ok {
			return stack[i]
		}
	}
	return nil
}

func isString(t types.Type) bool {
	if t == nil {
		return false
	}
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsString != 0
}

// checkAppends reports the self-appends of file and returns the edits of their
// fixes. The first self-append of a variable carries the fix of the variable.
func checkAppends(pass *analysis.Pass, file *ast.File) []analysis.TextEdit {
	var taken []analysis.TextEdit
	seen := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || !isSelfAppend(pass, assign) {
			return true
		}
		d := analysis.Diagnostic{Pos: assign.Pos(), End: assign.End(), Message: appendMessage}
		if id, ok := assign.Lhs[0].(*ast.Ident); ok {
			if v := pass.TypesInfo.Uses[id]; v != nil && !seen[v] {
				seen[v] = true
				if edits, ok := builderEdits(pass, file, v); ok {
					d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Build with a strings.Builder", TextEdits: edits}}
					taken = append(taken, edits...)
				}
			}
		}
		pass.Report(d)
		return true
	})
	return taken
}

// isSelfAppend reports whether assign makes a string out of its own value: by
// +=, or by assigning a chain or a call of a fmt.Sprint function that reads it.
func isSelfAppend(pass *analysis.Pass, assign *ast.AssignStmt) bool {
	if len(assign.Lhs) != len(assign.Rhs) || !isString(pass.TypesInfo.TypeOf(assign.Lhs[0])) {
		return false
	}
	if assign.Tok == token.ADD_ASSIGN {
		return true
	}
	if assign.Tok != token.ASSIGN {
		return false
	}
	for i, lhs := range assign.Lhs {
		var parts []ast.Expr
		switch rhs := ast.Unparen(assign.Rhs[i]).(type) {
		case *ast.BinaryExpr:
			ops, _ := operands(rhs)
			for _, op := range ops {
				parts = append(parts, op.expr)
			}
		case *ast.CallExpr:
			if isSprint(pass, rhs) {
				parts = rhs.Args
			}
		}
		want := types.ExprString(lhs)
		if slices.ContainsFunc(parts, func(p ast.Expr) bool { return p != nil && types.ExprString(ast.Unparen(p)) == want }) {
			return true
		}
	}
	return false
}

func isSprint(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	f, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	return ok && f.Pkg() != nil && f.Pkg().Path() == "fmt" &&
		slices.Contains([]string{"Sprint", "Sprintf", "Sprintln"}, f.Name())
}

func insert(pos token.Pos, text string) analysis.TextEdit {
	return replace(pos, pos, text)
}

func replace(pos, end token.Pos, text string) analysis.TextEdit {
	return analysis.TextEdit{Pos: pos, End: end, NewText: []byte(text)}
}

func hasComment(file *ast.File, pos, end token.Pos) bool {
	return slices.ContainsFunc(file.Comments, func(c *ast.CommentGroup) bool {
		return c.Pos() >= pos && c.End() <= end
	})
}

// importName returns the name that refers at pos to the standard library
// package path, and the edits that import it, none when the file already does.
// It returns false when another declaration takes the name.
func importName(pass *analysis.Pass, file *ast.File, pos token.Pos, path string) (string, []analysis.TextEdit, bool) {
	name, imported := path, false
	quoted := strconv.Quote(path)
	for _, spec := range file.Imports {
		if spec.Path.Value != quoted || (spec.Name != nil && spec.Name.Name == "_") {
			continue
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imported = true
		break
	}
	_, object := pass.TypesInfo.Scopes[file].Innermost(pos).LookupParent(name, pos)
	if !imported {
		return name, []analysis.TextEdit{importEdit(file, quoted)}, object == nil
	}
	pkg, ok := object.(*types.PkgName)
	return name, nil, ok && pkg.Imported().Path() == path
}

// operand is one operand of a chain: either an expression, or one or more
// string literals that follow each other.
type operand struct {
	expr     ast.Expr
	literals []*ast.BasicLit
}

// operands flattens a chain, grouping the string literals that follow each
// other. It also reports whether the chain holds parentheses.
func operands(chain ast.Expr) (ops []operand, parens bool) {
	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		parens = parens || ast.Unparen(e) != e
		switch x := ast.Unparen(e).(type) {
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				walk(x.X)
				walk(x.Y)
				return
			}
		case *ast.BasicLit:
			// A string chain has no other literals.
			if last := len(ops) - 1; last >= 0 && ops[last].expr == nil {
				ops[last].literals = append(ops[last].literals, x)
				return
			}
			ops = append(ops, operand{literals: []*ast.BasicLit{x}})
			return
		}
		ops = append(ops, operand{expr: e})
	}
	walk(chain)
	return ops, parens
}
