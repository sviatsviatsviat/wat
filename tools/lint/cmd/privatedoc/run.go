package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/wat/tools/lint/privatedoc"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(privatedoc.Analyzer, args, stdout, stderr)
}
