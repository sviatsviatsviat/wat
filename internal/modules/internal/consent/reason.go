package consent

import "fmt"

// Reason returns text followed by cite, which a guard's cite setting holds.
// An empty cite adds nothing, so no reason ends with a stray space.
func Reason(text, cite string) string {
	if cite == "" {
		return text
	}
	return fmt.Sprintf("%s %s", text, cite)
}
