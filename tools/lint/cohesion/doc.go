// Package cohesion reports cohesive units that do not live in a file of their
// own, over a whole module at once.
//
// A func that is handed over as a value, as to a table of commands or a
// registration, is registered rather than private: it is part of no unit, though
// it can head one. Any other declaration is private to a func when every use of it in the package starts
// at that func, directly or through other declarations that are private to it.
// A unit is a func, its head, with the funcs, consts, vars and types that are
// private to it. It qualifies for a file of its own when it has at least
// Limits.MinHelpers helper funcs, or at least one helper func and
// Limits.MinLines lines of funcs. A helper that qualifies as a unit heads that
// unit and is not part of the unit around it. Everything of a qualifying unit
// belongs in the file named after its head, lowercased. A type with methods
// heads a unit too, whose helpers belong in the file that declares the type; the
// type is never part of another unit, and neither it nor its methods move, as
// package classfile places them. A type does not move into a file that holds a
// struct with methods.
//
// Only non-test files are read, so a test is never a user and a test file never
// changes. A declaration that another package uses belongs to no unit; uses in a
// package whose name ends in "test", which is test support, do not count.
//
// An exported func whose only use in the module is one func or method of another
// package is reported too, without moves: it belongs to that func, but moving it
// changes the packages.
package cohesion
