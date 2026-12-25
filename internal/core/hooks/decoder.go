package hooks

// Decoder parses raw JSON into a decoded event value.
type Decoder func(raw []byte) (any, error)
