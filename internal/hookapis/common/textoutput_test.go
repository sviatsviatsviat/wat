package common

// textOutput is a pointer-typed output, as the plain result structs will be.
type textOutput struct{ text string }

func (*textOutput) isPing() {}

func (*textOutput) IsZero() bool { return false }

func (*textOutput) Stop() bool { return false }

func (*textOutput) Encode() ([]byte, int, error) { return []byte("x"), 0, nil }

func (o *textOutput) Merge(Output) (Output, []string, error) {
	return o, nil, nil
}
