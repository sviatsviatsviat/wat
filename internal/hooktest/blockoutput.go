package hooktest

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// BlockOutput is a native response that blocks with its text on stdout and exit
// code 2, which no response wat builds does, for tests of how the CLI passes a
// hook's exit code on.
type BlockOutput string

var _ common.Output = BlockOutput("")

// IsZero is false: the response always blocks.
func (BlockOutput) IsZero() bool { return false }

// Stop is true: a block ends the hook chain.
func (BlockOutput) Stop() bool { return true }

// Encode returns the text and exit code 2.
func (o BlockOutput) Encode() ([]byte, int, error) { return []byte(o), 2, nil }

// Merge keeps the first block.
func (o BlockOutput) Merge(common.Output) (common.Output, []string, error) { return o, nil, nil }
