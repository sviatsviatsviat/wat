package privatedoc

import (
	"bytes"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const message = "comment on an unexported declaration; state a contract on the exported declaration that owns it, or a reason inside the body"

func report(pass *analysis.Pass, groups ...*ast.CommentGroup) {
	for _, group := range groups {
		if group == nil || !slices.ContainsFunc(group.List, isProse) {
			continue
		}
		pass.Report(analysis.Diagnostic{
			Pos:     group.Pos(),
			End:     group.End(),
			Message: message,
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Delete the prose",
				TextEdits: deletions(pass, group),
			}},
		})
	}
}

func isProse(c *ast.Comment) bool {
	text := (&ast.CommentGroup{List: []*ast.Comment{c}}).Text()
	return strings.TrimSpace(text) != "" && !strings.HasPrefix(strings.TrimSpace(text), "#nosec")
}

func deletions(pass *analysis.Pass, group *ast.CommentGroup) []analysis.TextEdit {
	file := pass.Fset.File(group.Pos())
	src, err := pass.ReadFile(file.Name())
	if err != nil {
		return nil
	}
	var edits []analysis.TextEdit
	for _, c := range group.List {
		blank := strings.TrimSpace(strings.TrimPrefix(c.Text, "//")) == ""
		if !isProse(c) && !blank {
			continue
		}
		line := file.Line(c.Pos())
		start, end := c.Pos(), c.End()
		before := src[file.Offset(file.LineStart(line)):file.Offset(start)]
		if len(bytes.TrimSpace(before)) == 0 && line < file.LineCount() {
			start, end = file.LineStart(line), file.LineStart(file.Line(end)+1)
		} else {
			start -= token.Pos(len(before) - len(bytes.TrimRight(before, " \t")))
		}
		edits = append(edits, analysis.TextEdit{Pos: start, End: end})
	}
	return edits
}
