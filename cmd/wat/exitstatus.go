package main

import "fmt"

// exitStatus is the error a command's Run returns to end wat with a non-zero
// exit code; run maps it back to the code.
type exitStatus int

func (e exitStatus) Error() string { return fmt.Sprintf("exit status %d", int(e)) }

// status turns the exit code of a command's behavior into what Kong expects
// of Run: nil for exitOK, an exitStatus otherwise.
func status(code int) error {
	if code == exitOK {
		return nil
	}
	return exitStatus(code)
}
