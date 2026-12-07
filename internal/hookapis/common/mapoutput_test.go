package common

// mapOutput is an interface-held value whose dynamic type is not comparable.
type mapOutput struct{ m map[string]string }

func (mapOutput) isPing() {}

func (mapOutput) IsZero() bool { return false }

func (mapOutput) Stop() bool { return false }

func (mapOutput) Encode() ([]byte, int, error) { return nil, 0, nil }

func (o mapOutput) Merge(Output) (Output, []string, error) {
	return o, nil, nil
}
