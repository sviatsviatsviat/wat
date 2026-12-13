package settings_test

import "errors"

const rejectedDir = "rejected"

type stubSettings struct {
	Dir string `json:"dir"`
}

func (s stubSettings) Validate() error {
	if s.Dir == rejectedDir {
		return errors.New("bad dir")
	}
	return nil
}
