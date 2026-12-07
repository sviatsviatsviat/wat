package common

// ContextOutput is the native response that only adds text to the model's
// context. A nil *ContextOutput is no response.
type ContextOutput struct {
	text   string
	encode func(text string) ([]byte, int, error)
}

// NewContextOutput returns the response that adds text, which encode renders in
// the agent's wire form. An empty text is a zero response.
func NewContextOutput(text string, encode func(string) ([]byte, int, error)) *ContextOutput {
	return &ContextOutput{text: text, encode: encode}
}

// IsZero reports whether there is no text to add.
func (o *ContextOutput) IsZero() bool { return o.text == "" }

// Stop is false: added context ends no hook chain.
func (*ContextOutput) Stop() bool { return false }

// Encode renders the text with the agent's encoder.
func (o *ContextOutput) Encode() ([]byte, int, error) { return o.encode(o.text) }

// Merge joins the texts. Another kind of response is an error.
func (o *ContextOutput) Merge(other Output) (Output, []string, error) {
	peer, ok := other.(*ContextOutput)
	if !ok {
		return nil, nil, ErrMergeType(o, other)
	}
	return NewContextOutput(JoinContextStrings(o.text, peer.text), o.encode), nil, nil
}
