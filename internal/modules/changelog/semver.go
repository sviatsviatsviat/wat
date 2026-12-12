package changelog

import (
	"strings"
)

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

func compareNumbers(a, b string) int {
	// Compared as strings, so a version number is not limited to an integer.
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

func isNumeric(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}
