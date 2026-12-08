package main

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/modver"
)

// watModuleVersionFn resolves the module/CLI version. Tests replace it.
var watModuleVersionFn = modver.Resolve

func runVersion() int {
	v := strings.TrimSpace(watModuleVersionFn())
	if v == "" {
		_, _ = fmt.Fprintln(stderr, "wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
		return exitRuntimeFailure
	}
	_, _ = fmt.Fprintln(stdout, v)
	return exitOK
}
