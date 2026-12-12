// Package classfile reports a class, a named struct type with a method,
// declared outside the file named after it: the lowercased name plus ".go", or
// "_test.go" for a test class. Its methods belong there too, though a test file
// may add methods to a non-test class. Such a file holds no other type, unless
// one is named after the file.
//
// # Use
//
// Detect serves both the golangci-lint module plugin "classfile", which the
// package registers and .custom-gcl.yml loads, and the fix command in
// tools/lint/cmd/classfile.
package classfile
