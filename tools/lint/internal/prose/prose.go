// Package prose tells the comment lines written for a reader from those a tool
// reads.
package prose

import (
	"go/ast"
	"regexp"
	"strings"
)

// Is reports whether c is text for a reader: not a blank comment line, and not
// a directive such as //go:embed, //nolint or #nosec.
func Is(c *ast.Comment) bool {
	text := strings.TrimSpace((&ast.CommentGroup{List: []*ast.Comment{c}}).Text())
	// Text keeps #nosec, and a //nolint that names no linter, which gofmt
	// spaces out in a doc comment.
	return text != "" && !strings.HasPrefix(text, "#nosec") && !bareNolint.MatchString(text)
}

var bareNolint = regexp.MustCompile(`^nolint(:|\s*//|$)`)

// Text is the text of group without its directives.
func Text(group *ast.CommentGroup) string {
	kept := &ast.CommentGroup{}
	for _, c := range group.List {
		// A blank line is not prose either, but it ends a paragraph.
		if Is(c) || strings.TrimSpace(c.Text) == "//" {
			kept.List = append(kept.List, c)
		}
	}
	return kept.Text()
}
