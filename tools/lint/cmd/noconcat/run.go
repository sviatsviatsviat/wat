package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/wat/tools/lint/noconcat"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(noconcat.Analyzer, args, stdout, stderr)
}
