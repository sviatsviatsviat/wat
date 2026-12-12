package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/commentsize"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/analyzercmd"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(commentsize.Analyzer, args, stdout, stderr)
}
