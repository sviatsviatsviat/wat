package main

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
)

type initCmd struct {
	Path string `arg:"" optional:"" default:"." help:"directory that gets .wat/"`
}

func newInitCmd() command { return &initCmd{} }

func (c initCmd) run() int {
	deps := watInitDepsFn()
	if err := initproj.Init(c.Path, deps.Modules, deps.Deps, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat init: %v\n", err)
		return exitRuntimeFailure
	}
	return exitOK
}
