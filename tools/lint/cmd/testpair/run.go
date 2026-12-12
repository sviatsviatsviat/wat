package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/wat/tools/lint/testpair"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(testpair.Analyzer, args, stdout, stderr)
}
