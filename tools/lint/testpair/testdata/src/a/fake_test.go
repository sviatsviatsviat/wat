package a

import "testing"

type fake struct{}

func (fake) TestNothing() {}

func Testable() {}

func TestMain(*testing.M) {}
