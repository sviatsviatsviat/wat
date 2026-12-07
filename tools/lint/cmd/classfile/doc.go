// Command classfile reports and repairs Go classes that are not declared in a
// file named after them, the rule that the classfile linter in
// tools/lint/classfile enforces.
//
// Usage:
//
//	go -C tools/lint run ./cmd/classfile [-fix] [dir ...]
//
// Each dir, "." by default and relative to tools/lint when run as above, is
// walked recursively, skipping hidden directories, testdata, vendor and
// node_modules; a trailing "/..." is accepted and ignored. Without -fix the command prints the findings as
// file:line:column: message and exits 1 when there are any. With -fix it moves
// each misplaced class, stray method and foreign type into the file the rule
// names, repeats until nothing can be moved, prints what is left and exits 1
// if anything is. Usage errors and files that do not parse exit 2.
//
// A move copies the source text of the declaration, with its doc comment, so
// comments and formatting survive; the touched files then go through
// goimports to drop unused imports. A file left without declarations or
// comments is deleted. Files with a build constraint, by comment or by a
// GOOS or GOARCH suffix in the name, are never changed: their findings stay
// for a manual move. Generated files are ignored.
package main
