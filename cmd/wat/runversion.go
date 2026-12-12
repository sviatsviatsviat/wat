package main

import (
	"fmt"
	"io"
	"strings"
)

func runVersion(resolve func() string, stdout, stderr io.Writer) int {
	v := strings.TrimSpace(resolve())
	if v == "" {
		_, _ = fmt.Fprintln(stderr, "wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
		return exitRuntimeFailure
	}
	_, _ = fmt.Fprintln(stdout, v)
	return exitOK
}
