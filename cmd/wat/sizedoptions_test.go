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
	settings.Switch
	One   settings.Switch `json:"one"`
	Sized sizedOptions    `json:"sized"`
}

func buildDemo(cfg settings.Config) *modules.Registry {
	r := modules.NewRegistry(hooktest.Agents())
	on := settings.Switch{Enabled: true}
	s, m := modules.NewRegistrar(cfg, r).Module(demoModuleName, demoSettings{Switch: on, One: on, Sized: sizedOptions{Enabled: true, KiB: 5}})
	noop := func(context.Context, *checksapi.Repo) error { return nil }
	m.AddCheck(s.One.Enabled, "one", "first", noop)
	m.AddCheck(s.Sized.Enabled, "sized", "second", noop)
	return r
}
