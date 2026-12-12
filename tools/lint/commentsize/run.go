package commentsize

import (
	"go/doc/comment"

	"golang.org/x/tools/go/analysis"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/prose"
)

// MaxWords is the most words of prose that one comment may hold.
const MaxWords = 30

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, group := range file.Comments {
			if group == file.Doc {
				continue
			}
			// Text drops the directive lines, which are not prose.
			var parser comment.Parser
			if n := prose.Words(parser.Parse(group.Text()).Content); n > MaxWords {
				pass.Reportf(group.Pos(), "comment has %d words of prose, more than the limit of %d; keep what the code and the name cannot say", n, MaxWords)
			}
		}
	}
	return nil, nil
}
