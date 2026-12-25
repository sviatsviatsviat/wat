package rules

import "fmt"

// Cited returns text followed by cite, which the cite setting of a check holds.
// An empty cite adds nothing, so no text ends with a stray space.
func Cited(text, cite string) string {
	if cite == "" {
		return text
	}
	return fmt.Sprintf("%s %s", text, cite)
}
