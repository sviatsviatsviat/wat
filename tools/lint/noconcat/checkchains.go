package noconcat

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// checkChains reports the chains of file. taken holds the edits of the other
// fixes of the file, which a fix of a chain must not overlap.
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

// minOperands is the number of operands from which a chain is reported.
const minOperands = 3

// isConcat reports whether e joins strings with +.
func isConcat(pass *analysis.Pass, e *ast.BinaryExpr) bool {
	return e.Op == token.ADD && isString(pass.TypesInfo.TypeOf(e))
}

// partOfChain reports whether the node under the top of stack is an operand of
// a longer chain, which is judged as a whole.
func partOfChain(pass *analysis.Pass, stack []ast.Node) bool {
	parent, ok := parentOf(stack).(*ast.BinaryExpr)
	return ok && isConcat(pass, parent)
}

// overlaps reports whether one of edits changes or inserts at a position of
// the text from pos to end.
func overlaps(edits []analysis.TextEdit, pos, end token.Pos) bool {
	return slices.ContainsFunc(edits, func(e analysis.TextEdit) bool {
		return e.Pos <= end && e.End >= pos
	})
}

// value returns the text of the literals of op, and whether one of them is raw.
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

// isLines reports whether op joins literals into text of several lines that a
// raw string literal can hold.
func isLines(op operand) bool {
	if len(op.literals) < 2 {
		return false
	}
	text, _ := value(op)
	return strings.Contains(text[:max(len(text)-1, 0)], "\n") && canBeRaw(text)
}

// canBeRaw reports whether a raw string literal can hold text: it has no way
// to write a backquote, and drops carriage returns.
func canBeRaw(text string) bool {
	return !strings.ContainsAny(text, "`\r")
}

// checkLines reports each group of literals of ops that should be one raw
// literal. A group is fixed unless parentheses or comments are in the way.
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
