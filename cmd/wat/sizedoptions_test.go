package main

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type sizedOptions struct {
	Enabled bool  `json:"enabled"`
	KiB     int64 `json:"kib"`
}

type demoSettings struct {
	Enabled bool            `json:"enabled"`
	One     settings.Switch `json:"one"`
	Sized   sizedOptions    `json:"sized"`
}

func buildDemo(cfg settings.Config) *modules.Registry {
	s := demoSettings{Enabled: true, One: settings.Switch{Enabled: true}, Sized: sizedOptions{Enabled: true, KiB: 5}}
	cfg.BindSettings(demoModuleName, &s)
	noop := func(context.Context, *checksapi.Repo) error { return nil }
	r := modules.NewRegistry(hooktest.Agents())
	r.AddCheck(checksapi.New(demoModuleName, "one", "first", s.Enabled && s.One.Enabled, noop))
	r.AddCheck(checksapi.New(demoModuleName, "sized", "second", s.Enabled && s.Sized.Enabled, noop))
	return r
}
