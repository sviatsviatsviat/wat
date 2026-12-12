package noconcat

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func checkChains(pass *analysis.Pass, file *ast.File, taken []analysis.TextEdit) {
	// A chain inside a fixed one waits for the next run.
	var fixedEnd token.Pos
	ast.PreorderStack(file, nil, func(n ast.Node, stack []ast.Node) bool {
		chain, ok := n.(*ast.BinaryExpr)
		if !ok || !isConcat(pass, chain) || partOfChain(pass, stack) {
			return true
		}
		// A self-append is reported as such, whatever it is made of.
		if assign, ok := parentOf(stack).(*ast.AssignStmt); ok && isSelfAppend(pass, assign) {
			return true
		}
		ops, parens := operands(chain)
		if pass.TypesInfo.Types[chain].Value != nil || len(ops) < minOperands {
			checkLines(pass, file, ops, parens, taken)
			return true
		}
		d := analysis.Diagnostic{Pos: chain.Pos(), End: chain.End(), Message: chainMessage}
		if chain.Pos() >= fixedEnd {
			if fix, end, ok := formatFix(pass, file, chain, ops, stack, taken); ok {
				d.SuggestedFixes = []analysis.SuggestedFix{fix}
				fixedEnd = end
			}
		}
		pass.Report(d)
		return true
	})
}

const chainMessage = "string concatenation of 3 or more operands; format it with fmt.Sprintf"

const linesMessage = "multiline string joined from literals; write it as a raw string literal"

const minOperands = 3

func isConcat(pass *analysis.Pass, e *ast.BinaryExpr) bool {
	return e.Op == token.ADD && isString(pass.TypesInfo.TypeOf(e))
}

func partOfChain(pass *analysis.Pass, stack []ast.Node) bool {
	parent, ok := parentOf(stack).(*ast.BinaryExpr)
	return ok && isConcat(pass, parent)
}

func overlaps(edits []analysis.TextEdit, pos, end token.Pos) bool {
	return slices.ContainsFunc(edits, func(e analysis.TextEdit) bool {
		return e.Pos <= end && e.End >= pos
	})
}

func value(op operand) (string, bool) {
	var b strings.Builder
	raw := false
	for _, lit := range op.literals {
		// The parser accepted the literal.
		text, _ := strconv.Unquote(lit.Value)
		b.WriteString(text)
		raw = raw || lit.Value[0] == '`'
	}
	return b.String(), raw
}

func isLines(op operand) bool {
	if len(op.literals) < 2 {
		return false
	}
	text, _ := value(op)
	return strings.Contains(text[:max(len(text)-1, 0)], "\n") && canBeRaw(text)
}

func canBeRaw(text string) bool {
	return !strings.ContainsAny(text, "`\r")
}

func checkLines(pass *analysis.Pass, file *ast.File, ops []operand, parens bool, taken []analysis.TextEdit) {
	for _, op := range ops {
		if !isLines(op) {
			continue
		}
		pos, end := op.literals[0].Pos(), op.literals[len(op.literals)-1].End()
		d := analysis.Diagnostic{Pos: pos, End: end, Message: linesMessage}
		if !parens && !hasComment(file, pos, end) && !overlaps(taken, pos, end) {
			text, _ := value(op)
			d.SuggestedFixes = []analysis.SuggestedFix{{
				Message:   "Join into a raw string literal",
				TextEdits: []analysis.TextEdit{{Pos: pos, End: end, NewText: rawLiteral(text)}},
			}}
		}
		pass.Report(d)
	}
}

func rawLiteral(text string) []byte {
	return append(append([]byte{'`'}, text...), '`')
}
