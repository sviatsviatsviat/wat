package common

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

type settingsEnv struct{ value any }

func (settingsEnv) Root() string { return "/r" }

func (e settingsEnv) Settings() any { return e.value }

func (settingsEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }
