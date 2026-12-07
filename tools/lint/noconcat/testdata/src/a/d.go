package a

import format "fmt"

func renamed(a string) string {
	format.Println()
	return "<" + a + ">" // want `string concatenation`
}
