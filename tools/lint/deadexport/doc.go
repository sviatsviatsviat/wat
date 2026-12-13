// Package deadexport reports exported names that no non-test code uses, over a
// whole module at once, which a per-package analyzer cannot do. A name that
// only tests use is reported like an unused one, so deleting the test does not
// hide the finding.
//
// # Uses
//
// A func, method, interface method, type, package-level const or var, or struct
// field needs a use in a non-test file, outside its own declaration: a receiver
// does not use its type, nor a recursive call its func. A func without a
// receiver, const or var needs that use in another package.
//
// # Implicit uses
//
// A method counts as used when its type implements an interface from outside
// the module, or one whose method of that name is called. Signatures with type
// parameters compare by counts only. An unkeyed composite literal uses every
// field. A struct field tagged `cmd:""`, which Kong fills by reflection, counts,
// as does its type's Run method.
//
// # Encoded fields
//
// A value passed to an encoding/json encoder uses the fields it writes, as far
// as the argument's static type shows them: an any or a type parameter shows
// none. An embedded field is not reported. A field that is only decoded into
// has no use and is reported.
//
// # Packages
//
// A package with declarations that no package imports, other than a main
// package, is reported, because its names can use each other. A package whose
// name ends in "test" is test support: its names are not checked, and its uses
// are test uses.
package deadexport
