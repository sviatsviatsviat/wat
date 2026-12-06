package changelog

import (
	"slices"
	"strings"
)

// compareVersions orders the versions a and b, each "X.Y.Z" or "X.Y.Z-pre"
// without a prefix, by SemVer 2.0.0 precedence. It returns a negative number
// when a is older than b, zero when they have the same precedence and a
// positive number when a is newer.
func compareVersions(a, b string) int {
	coreA, preA, hasPreA := strings.Cut(a, "-")
	coreB, preB, hasPreB := strings.Cut(b, "-")
	if c := slices.CompareFunc(strings.Split(coreA, "."), strings.Split(coreB, "."), compareNumbers); c != 0 {
		return c
	}
	switch {
	case hasPreA && hasPreB:
		return slices.CompareFunc(strings.Split(preA, "."), strings.Split(preB, "."), comparePreRelease)
	case hasPreA:
		return -1
	case hasPreB:
		return 1
	}
	return 0
}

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
