package main

import "github.com/sviatsviatsviat/wat/internal/setting"

// sizedOptions are the settings of the sized check of testInitCLI.
type sizedOptions struct {
	KiB int64 `json:"kib"`
}

// Validate rejects a limit below 1.
func (o sizedOptions) Validate() error {
	return setting.Field("kib", setting.AtLeast(o.KiB, 1))
}
