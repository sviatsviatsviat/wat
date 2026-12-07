package changelog

import (
	"strings"
)

// comparePreRelease orders two pre-release identifiers: numeric ones by value,
// below alphanumeric ones, which compare in ASCII order.
func comparePreRelease(a, b string) int {
	switch numA, numB := isNumeric(a), isNumeric(b); {
	case numA && numB:
		return compareNumbers(a, b)
	case numA:
		return -1
	case numB:
		return 1
	}
	return strings.Compare(a, b)
}

// compareNumbers orders two strings of decimal digits by value, whatever their
// length, so that a version number is not limited to the range of an integer.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// isNumeric reports whether s is one or more decimal digits.
func isNumeric(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}
