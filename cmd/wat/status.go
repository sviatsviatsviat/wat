package main

import "github.com/sviatsviatsviat/wat/cmd/wat/internal/exitstatus"

func status(code int) error {
	if code == exitOK {
		return nil
	}
	return exitstatus.Status(code)
}
