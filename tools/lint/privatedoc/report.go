package privatedoc

import (
	"bytes"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/prose"
)

const message = "comment on an unexported declaration; state a contract on the exported declaration that owns it, or a reason inside the body"

func report(pass *analysis.Pass, groups ...*ast.CommentGroup) {
	for _, group := range groups {
		if group == nil || !slices.ContainsFunc(group.List, prose.Is) {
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

func deletions(pass *analysis.Pass, group *ast.CommentGroup) []analysis.TextEdit {
	file := pass.Fset.File(group.Pos())
	src, err := pass.ReadFile(file.Name())
	if err != nil {
		return nil
	}
	var edits []analysis.TextEdit
	for _, c := range group.List {
		blank := strings.TrimSpace(strings.TrimPrefix(c.Text, "//")) == ""
		if !prose.Is(c) && !blank {
			continue
		}
		start, end := c.Pos(), c.End()
		before := src[file.Offset(file.LineStart(file.Line(start))):file.Offset(start)]
		after, _, _ := bytes.Cut(src[file.Offset(end):], []byte("\n"))
		// Code on the comment's first or last line must survive.
		if len(bytes.TrimSpace(after)) == 0 {
			if len(bytes.TrimSpace(before)) == 0 {
				start = file.LineStart(file.Line(start))
				end = file.Pos(min(file.Offset(end)+len(after)+1, file.Size()))
			} else {
				start -= token.Pos(len(before) - len(bytes.TrimRight(before, " \t")))
			}
		}
		edits = append(edits, analysis.TextEdit{Pos: start, End: end})
	}
	return edits
}
