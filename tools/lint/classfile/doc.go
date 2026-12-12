// Package classfile reports Go classes that are not declared in a file named
// after them.
//
// A class is a named struct type, generic or empty, with at least one method.
// Its file is the lowercased type name plus ".go", or plus "_test.go" when the
// class is declared in a test file, so ResultHook lives in resulthook.go and a
// test fake named fakeClock in fakeclock_test.go. The methods of a class are
// declared in that file too, except that a method on a class from a non-test
// file may be declared in a test file. A file that holds a class holds no other
// type, unless the lowercased name of that type is the file's own name.
//
// Detect is the detection over the files of one package, shared by the analyzer
// and by the fix command in tools/lint/cmd/classfile. The package also
// registers itself as the golangci-lint module plugin "classfile", which a
// custom golangci-lint binary built from .custom-gcl.yml loads.
package classfile
