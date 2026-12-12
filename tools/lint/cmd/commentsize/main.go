// Command commentsize lists the comments that the commentsize linter in
// tools/lint/commentsize rejects, without building the custom golangci-lint.
//
// Usage:
//
//	go -C tools/lint run ./cmd/commentsize [packages]
//
// It takes the flags of the go/analysis single checker, prints each finding as
// file:line:column: message and exits non-zero when there are any.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/sviatsviatsviat/wat/tools/lint/commentsize"
)

func main() {
	singlechecker.Main(commentsize.Analyzer)
}
