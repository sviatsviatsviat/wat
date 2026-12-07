// Command deadexport lists the exported names of a Go module that no non-test
// code uses, as package deadexport defines them.
//
// Usage:
//
//	deadexport [dir]
//
// dir is the module's root, "." when omitted. The findings go to stdout, and
// the exit code is 0 without findings, 1 with findings and 2 when the module
// cannot be loaded or the arguments are wrong.
package main
