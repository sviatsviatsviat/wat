// Package testpair reports test files that hold tests of no source file.
//
// A _test.go file with a Test, Benchmark, Fuzz or Example func needs the .go
// file of its name beside it. Files without such funcs pass, as does a package
// whose only source, if any, is doc.go. It registers the golangci-lint module
// plugin "testpair".
package testpair
