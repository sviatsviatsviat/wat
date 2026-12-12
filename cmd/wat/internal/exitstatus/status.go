package exitstatus

import "fmt"

// Status is the error that a command returns to make wat exit with that code,
// once it has reported why.
type Status int

func (s Status) Error() string { return fmt.Sprintf("exit status %d", int(s)) }
