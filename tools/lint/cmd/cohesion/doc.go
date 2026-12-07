// Command cohesion reports and repairs cohesive units that do not live in a file
// of their own, as package tools/lint/cohesion defines them.
//
// Usage:
//
//	go -C tools/lint run ./cmd/cohesion [-fix] [-cross] [-min-helpers n] [-min-lines n] [dir]
//
// The module in dir, "." by default and relative to tools/lint when run as
// above, is checked. Without -fix the command prints the findings as
// file:line:column: message and exits 1 when there are any. With -fix it moves
// the declarations of each unit into its file, as package
// tools/lint/internal/mover does, prints what is left and exits 1 if anything
// is: a unit that touches a file with a build constraint stays for a manual
// move. The exported funcs that one func of another package alone uses are
// findings only with -cross, and are never moved. Usage errors and a module that
// does not load exit 2.
package main
