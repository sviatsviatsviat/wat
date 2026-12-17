package adapters_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type output struct{}

func (*output) IsZero() bool { return false }

func (*output) Stop() bool { return false }

func (*output) Merge(common.Output) (common.Output, error) { return nil, nil }

func (*output) Encode() ([]byte, int, error) { return nil, 0, nil }
