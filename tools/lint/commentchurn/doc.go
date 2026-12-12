// Package commentchurn finds comments that changed where the code did not: a
// file in which only comments differ, and a declaration reworded in a file that
// also changes code.
//
// Code is compared as Go tokens, so formatting and prose do not count as a
// change, while directive lines and the output comment of an example do. A
// declaration is matched across the changes by its package directory, receiver
// and name, so one that moved to another file is still compared.
//
// The findings are questions, not errors: a comment can rightly change when the
// code that made it wrong is elsewhere.
package commentchurn
