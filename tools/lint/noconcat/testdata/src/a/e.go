package a

import "strings"

func merged(a string) string {
	return "<" + strings.ToUpper(a) + ">" // want `string concatenation`
}
