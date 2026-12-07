package a

import (
	"strings"
)

func imported(a string) string {
	return "<" + strings.ToUpper(a) + ">" // want `string concatenation`
}

func importedTwice(a string) string {
	return "[" + a + "]" // want `string concatenation`
}
