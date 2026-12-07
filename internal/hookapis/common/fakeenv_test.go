package common

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

type fakeEnv struct{}

func (fakeEnv) Root() string { return "/repo" }

func (fakeEnv) Settings() any { return nil }

func (fakeEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }
