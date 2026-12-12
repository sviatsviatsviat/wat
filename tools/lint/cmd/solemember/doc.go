// Command solemember lists the files that the solemember linter rejects,
// without building the custom golangci-lint.
//
// Usage:
//
//	go -C tools/lint run ./cmd/solemember [dir]
//
// It exits 1 on findings and 2 on usage or load errors. There is no fix.
package main
