package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type loaded struct {
	root   string
	checks []checksapi.Check
	hooks  []common.Hook
	config *config.File
	err    error
}
