package noconcat

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// formatArgs returns the quoted format string of ops and its arguments.
func formatArgs(pass *analysis.Pass, ops []operand) (string, []string) {
	var layout strings.Builder
	var args []string
	raw := false
	for _, op := range ops {
		if op.expr == nil {
			text, isRaw := value(op)
			layout.WriteString(strings.ReplaceAll(text, "%", "%%"))
			raw = raw || isRaw || isLines(op)
			continue
		}
		layout.WriteString("%s")
		args = append(args, argument(pass, op.expr))
	}
	if raw && canBeRaw(layout.String()) {
		return string(rawLiteral(layout.String())), args
	}
	return strconv.Quote(layout.String()), args
}

// argument returns the text that gives %s the value of e.
func argument(pass *analysis.Pass, e ast.Expr) string {
	text := source(pass.Fset, e)
	// %s would call these methods instead of printing the string itself.
	if hasMethod(pass.TypesInfo.TypeOf(e), "String", "Error", "Format") {
		return fmt.Sprintf("string(%s)", text)
	}
	return text
}

func hasMethod(t types.Type, names ...string) bool {
	set := types.NewMethodSet(t)
	return slices.ContainsFunc(names, func(name string) bool { return set.Lookup(nil, name) != nil })
}
