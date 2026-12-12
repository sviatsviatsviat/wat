package commentchurn

import (
	"go/ast"
	"go/scanner"
	"go/token"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/prose"
)

type splitter struct {
	fset *token.FileSet
	src  []byte
	file *ast.File
}

func (s splitter) split(from, to token.Pos) (code, text string) {
	var codes, texts strings.Builder
	codes.WriteString(tokens(s.src[s.offset(from):s.offset(to)]))
	for _, group := range s.file.Comments {
		if group.Pos() < from || group.End() > to {
			continue
		}
		output := exampleOutput.MatchString(group.Text())
		for _, c := range group.List {
			if output || !prose.Is(c) && strings.Trim(c.Text, "/ \t") != "" {
				codes.WriteString(c.Text)
			} else {
				texts.WriteString(c.Text)
			}
		}
	}
	return codes.String(), texts.String()
}

func (s splitter) offset(pos token.Pos) int {
	return s.fset.File(pos).Offset(pos)
}

var exampleOutput = regexp.MustCompile(`(?i)^(unordered )?output:`)

func tokens(src []byte) string {
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)
	var out strings.Builder
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out.String()
		}
		if tok == token.SEMICOLON {
			lit = ""
		}
		out.WriteString(tok.String())
		out.WriteString(lit)
		out.WriteByte(' ')
	}
}
