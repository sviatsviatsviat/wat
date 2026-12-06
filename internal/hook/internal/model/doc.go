// Package model holds the leaf unified event types and portable hook result
// interfaces used by portable host adapters. Host packages under
// internal/hook/internal/{claude,cursor,copilot} depend on model; they must not
// import internal/hook (import cycle).
package model
