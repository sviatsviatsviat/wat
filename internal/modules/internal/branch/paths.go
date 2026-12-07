package branch

import (
	"strings"
)

// splitNUL splits git's NUL-terminated output into its non-empty fields.
func splitNUL(out []byte) []string {
	var fields []string
	for field := range strings.SplitSeq(string(out), "\x00") {
		if field != "" {
			fields = append(fields, field)
		}
	}
	return fields
}
