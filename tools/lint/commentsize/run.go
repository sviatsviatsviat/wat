package commentsize

import (
	"go/doc/comment"

	"golang.org/x/tools/go/analysis"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/prose"
)

const maxWords = 30

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, group := range file.Comments {
			if group == file.Doc {
				continue
			}
			var parser comment.Parser
			if n := prose.Words(parser.Parse(prose.Text(group)).Content); n > maxWords {
				pass.Reportf(group.Pos(), "comment has %d words of prose, more than the limit of %d; keep what the code and the name cannot say", n, maxWords)
			}
		}
	}
	return nil, nil
}
