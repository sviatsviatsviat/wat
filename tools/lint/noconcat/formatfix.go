package noconcat

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// formatFix rewrites chain, or the WriteString call around it, to a call of
// fmt. It returns the end of the text it replaces, and false when no rewrite
// keeps the behavior and the comments.
func formatFix(pass *analysis.Pass, file *ast.File, chain *ast.BinaryExpr, ops []operand, stack []ast.Node, taken []analysis.TextEdit) (analysis.SuggestedFix, token.Pos, bool) {
	var none analysis.SuggestedFix
	// Sprintf returns a string, which is not assignable to a named string type.
	if !types.Identical(pass.TypesInfo.TypeOf(chain), types.Typ[types.String]) {
		return none, token.NoPos, false
	}
	var target ast.Node = chain
	function, leading := "Sprintf", []string(nil)
	if call, writer, ok := writeStringCall(pass, chain, stack); ok {
		target, function, leading = call, "Fprintf", []string{writer}
	}
	if hasComment(file, target.Pos(), target.End()) || overlaps(taken, target.Pos(), target.End()) {
		return none, token.NoPos, false
	}
	name, edits, ok := importName(pass, file, chain.Pos(), "fmt")
	if !ok {
		return none, token.NoPos, false
	}
	layout, args := formatArgs(pass, ops)
	params := append(append(leading, layout), args...)
	text := fmt.Sprintf("%s.%s(%s)", name, function, strings.Join(params, ", "))
	return analysis.SuggestedFix{
		Message:   fmt.Sprintf("Format with fmt.%s", function),
		TextEdits: append(edits, analysis.TextEdit{Pos: target.Pos(), End: target.End(), NewText: []byte(text)}),
	}, target.End(), true
}

// source prints e as gofmt would. Printing a parsed expression into a buffer
// cannot fail.
func source(fset *token.FileSet, e ast.Expr) string {
	var b bytes.Buffer
	_ = format.Node(&b, fset, e)
	return b.String()
}

// writeStringCall returns the call x.WriteString(chain) around chain and the
// io.Writer to give fmt.Fprintf in place of x, if x is one.
func writeStringCall(pass *analysis.Pass, chain ast.Expr, stack []ast.Node) (*ast.CallExpr, string, bool) {
	if len(stack) == 0 {
		return nil, "", false
	}
	call, ok := stack[len(stack)-1].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Args[0] != chain {
		return nil, "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "WriteString" {
		return nil, "", false
	}
	if s := pass.TypesInfo.Selections[sel]; s == nil || s.Kind() != types.MethodVal {
		return nil, "", false
	}
	receiver := pass.TypesInfo.Types[sel.X]
	switch {
	case isWriter(receiver.Type):
		return call, source(pass.Fset, sel.X), true
	case receiver.Addressable() && isWriter(types.NewPointer(receiver.Type)):
		return call, fmt.Sprintf("&%s", source(pass.Fset, sel.X)), true
	default:
		return nil, "", false
	}
}

// isWriter reports whether t has the method of io.Writer, without needing the
// package under analysis to import io.
func isWriter(t types.Type) bool {
	method := types.NewMethodSet(t).Lookup(nil, "Write")
	if method == nil {
		return false
	}
	signature, ok := method.Type().(*types.Signature)
	if !ok || signature.Params().Len() != 1 || signature.Results().Len() != 2 {
		return false
	}
	return types.Identical(signature.Params().At(0).Type(), types.NewSlice(types.Typ[types.Byte])) &&
		types.Identical(signature.Results().At(0).Type(), types.Typ[types.Int]) &&
		types.Identical(signature.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}
