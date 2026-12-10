// Package deadexport reports exported names that no non-test code uses, over a
// whole module at once, which a per-package analyzer cannot do.
//
// A name is a func, method, interface method, type, package-level const or var,
// or struct field. It needs a use in a file that is not a test file, outside its
// own declaration: a method receiver does not use its type, and a recursive call
// does not use its func. A name that only tests use and a name that nothing uses
// are reported alike, so deleting the test does not hide the finding.
//
// A method counts as used when its type implements, by method names and their
// parameter and result counts, an interface of a package outside the module or
// an interface whose method of that name is called. An unkeyed
// composite literal uses every field of its struct. A value passed to an
// encoding/json encoder uses the fields it writes, as far as the argument's
// static type shows them: an any or a type parameter shows none. An embedded
// field is not reported. A field that is only decoded into has no use and is
// reported.
//
// A struct field tagged `cmd:""`, which Kong fills in by reflection, counts as
// used, and so does the Run method of its type, which Kong calls.
//
// A package with declarations that no package imports, other than a main
// package, is reported too, because its names can use each other.
//
// A package whose name ends in "test" is test support: its names are not
// checked, and its uses are test uses.
package deadexport
