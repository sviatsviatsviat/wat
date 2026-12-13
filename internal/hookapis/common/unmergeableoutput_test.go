package common

import "errors"

type unmergeableOutput struct{ textOutput }

func (unmergeableOutput) IsZero() bool { return false }

func (unmergeableOutput) Stop() bool { return false }

func (unmergeableOutput) Merge(Output) (Output, error) { return nil, errors.New("boom") }
