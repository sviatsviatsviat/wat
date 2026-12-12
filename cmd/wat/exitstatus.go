package main

import "fmt"

type exitStatus int

func (e exitStatus) Error() string { return fmt.Sprintf("exit status %d", int(e)) }

func status(code int) error {
	if code == exitOK {
		return nil
	}
	return exitStatus(code)
}
