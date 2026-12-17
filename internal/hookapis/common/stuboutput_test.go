package common

type stubOutput struct{}

func (o *stubOutput) Encode() ([]byte, int, error)        { return nil, 0, nil }
func (o *stubOutput) Merge(other *stubOutput) *stubOutput { return other }
func (o *stubOutput) Stop() bool                          { return false }
