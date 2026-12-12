package checksapi

import "fmt"

// Finding is one violation reported by a check.
type Finding struct {
	// Check is the Name of the check that reported the finding, such as
	// "files.size".
	Check string
	// Where locates the violation, usually a repository-relative path with an
	// optional line, such as "docs/a.md:3". Empty when the violation has no
	// location.
	Where string
	// Message says what is wrong.
	Message string
}

// String returns "Check: Where: Message", or "Check: Message" when Where is
// empty.
func (f Finding) String() string {
	if f.Where == "" {
		return fmt.Sprintf("%s: %s", f.Check, f.Message)
	}
	return fmt.Sprintf("%s: %s: %s", f.Check, f.Where, f.Message)
}
