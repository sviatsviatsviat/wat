package model

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Unsent is embedded by a portable result, which no agent reads: only the
// output a native hook makes of it is checked, merged and encoded.
type Unsent struct{}

// IsZero reports false.
func (Unsent) IsZero() bool { return false }

// Stop reports false.
func (Unsent) Stop() bool { return false }

// Merge always fails.
func (Unsent) Merge(common.Output) (common.Output, error) {
	return nil, errors.New("a portable result cannot be merged")
}

// Encode always fails.
func (Unsent) Encode() (stdout []byte, exit int, err error) {
	return nil, 0, errors.New("a portable result cannot be encoded")
}
