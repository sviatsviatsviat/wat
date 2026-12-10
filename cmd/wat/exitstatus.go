package main

import "fmt"

// exitStatus is the error a command's Run returns to end wat with a non-zero
// exit code; run maps it back to the code.
type exitStatus int

func (e exitStatus) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
