// Package noconcat reports string concatenation where fmt.Sprintf, a
// strings.Builder or a raw string literal reads better.
//
// It reports three things:
//
//   - A chain of + that joins three or more operands into a string at run
//     time. String literals next to each other count as one operand, so a
//     literal split over lines does not add to the count. A chain of two
//     operands, and one made only of constants, are allowed.
//   - A string that appends to itself, anywhere: s += x, s = s + x,
//     s = x + s, or s = fmt.Sprintf(..., s, ...).
//   - String literals joined into text of several lines, such as
//     "a\n" + "b", which should be one raw literal. A trailing newline alone
//     does not make several lines, and text with a backquote or a carriage
//     return, which a raw literal cannot hold, is allowed.
//
// The command tools/lint/cmd/noconcat and golangci-lint run --fix apply the
// fixes: a chain becomes fmt.Sprintf, or
// fmt.Fprintf when it is the argument of the WriteString method of an
// io.Writer; a local string that only appends at its end becomes a
// strings.Builder; the literals become a raw literal. Imports are added. A fix
// can expose another finding, so run it until it changes nothing.
//
// There is no fix where a rewrite could change behavior or lose text: a result
// of a named string type, a comment in the rewritten text, a name that shadows
// the package, or an append to anything but such a local.
//
// The package registers itself as the golangci-lint module plugin "noconcat",
// which a custom golangci-lint binary built from .custom-gcl.yml loads.
package noconcat
