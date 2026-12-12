// Package privatedoc reports prose on a declaration that is not exported.
//
// It covers the doc and trailing comments of package-level functions, types,
// constants, variables, struct fields and interface methods, in test files
// too. A method of an unexported type, and a member of one, is not exported,
// whatever its name. A comment that a blank line separates from its
// declaration counts too, for the declaration that follows it, or else the one
// before it. A comment inside a function body or a literal is not a
// declaration's.
//
// Directive lines such as //go:embed, //nolint or #nosec are not prose: they
// are never reported, and the fix, which deletes the prose, keeps them.
//
// The package registers itself as the golangci-lint module plugin
// "privatedoc", which a custom golangci-lint binary built from
// .custom-gcl.yml loads.
package privatedoc
