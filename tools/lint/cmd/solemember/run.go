package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/wat/tools/lint/solemember"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(solemember.Analyzer, args, stdout, stderr)
}
