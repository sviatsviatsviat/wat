package common

import "fmt"

type mapOutput struct{ m map[string]string }

func (mapOutput) isPing() {}

func (mapOutput) IsZero() bool { return false }

func (mapOutput) Stop() bool { return false }

func (mapOutput) Encode() ([]byte, int, error) { return nil, 0, nil }

func (o mapOutput) Merge(other Output) (Output, error) {
	if _, ok := other.(mapOutput); !ok {
		return nil, fmt.Errorf("cannot merge %T", other)
	}
	return o, nil
}
