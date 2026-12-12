// Package commentsize reports a comment longer than 60 words of prose.
//
// A comment is one comment group: the doc comment of a declaration, or the
// consecutive comment lines of a function body, counted across wrapped lines
// and paragraphs. Code blocks, and directive lines such as //go:embed or
// //nolint, are not prose and do not count. The package overview, the doc
// comment of the package clause, is left to its own rule.
//
// The limit is MaxWords and is not configurable: a comment this long states
// what the code or a shorter comment would say, and a size limit that
// golangci-lint measures in line width would let a rewrap satisfy it.
//
// The package registers itself as the golangci-lint module plugin
// "commentsize", which a custom golangci-lint binary built from
// .custom-gcl.yml loads.
package commentsize
