// Command commentsize lists the comments that the commentsize linter in
// tools/lint/commentsize rejects.
//
// Usage:
//
//	go -C tools/lint run ./cmd/commentsize [dir]
//
// The module in dir, "." by default and relative to tools/lint when run as
// above, is checked, its test files included. It prints the findings as
// file:line:column: message and exits 1 when there are any. There is no fix.
// Generated files are ignored. Usage errors and a module that does not load
// exit 2.
package main
