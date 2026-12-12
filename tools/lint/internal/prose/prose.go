// Package prose tells the comment lines written for a reader from those a tool
// reads.
package prose

import (
	"go/ast"
	"strings"
)

// Is reports whether c is text for a reader: not a blank comment line, and not
// a directive such as //go:embed, //nolint or #nosec.
func Is(c *ast.Comment) bool {
	text := strings.TrimSpace((&ast.CommentGroup{List: []*ast.Comment{c}}).Text())
	return text != "" && !strings.HasPrefix(text, "#nosec")
}
