package commentsize

import (
	"go/ast"
	"go/doc/comment"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// MaxWords is the most words of prose that one comment may hold.
const MaxWords = 60

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, group := range file.Comments {
			if group == file.Doc {
				continue
			}
			if n := proseWords(group); n > MaxWords {
				pass.Reportf(group.Pos(), "comment has %d words of prose, more than the limit of %d; keep what the code and the name cannot say", n, MaxWords)
			}
		}
	}
	return nil, nil
}

// proseWords counts the words of group outside code blocks. Text drops the
// directive lines, which are not prose. A field with no letter or digit, such
// as a list bullet, is not a word.
func proseWords(group *ast.CommentGroup) int {
	var parser comment.Parser
	doc := parser.Parse(group.Text())
	prose := &comment.Doc{}
	for _, block := range doc.Content {
		if _, code := block.(*comment.Code); !code {
			prose.Content = append(prose.Content, block)
		}
	}
	var printer comment.Printer
	words := 0
	for _, field := range strings.Fields(string(printer.Text(prose))) {
		if strings.IndexFunc(field, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			words++
		}
	}
	return words
}
