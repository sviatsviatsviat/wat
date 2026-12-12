// Command privatedoc reports and deletes prose on unexported declarations, the
// rule that the privatedoc linter in tools/lint/privatedoc enforces.
//
// Usage:
//
//	go -C tools/lint run ./cmd/privatedoc [-fix] [dir]
//
// The module in dir, "." by default and relative to tools/lint when run as
// above, is checked, its test files included. Without -fix the command prints
// the findings as file:line:column: message and exits 1 when there are any.
// With -fix it deletes the prose, keeps the directives and formats the changed
// files. Generated files are ignored. Usage errors and a module that does not
// load exit 2.
package main
