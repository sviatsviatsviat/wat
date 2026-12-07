package adapt_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// output is a pointer type, so its zero value means no opinion.
type output struct{}

func (*output) IsZero() bool { return false }

func (*output) Stop() bool { return false }

func (*output) Merge(common.Output) (common.Output, []string, error) { return nil, nil, nil }

func (*output) Encode() ([]byte, int, error) { return nil, 0, nil }
