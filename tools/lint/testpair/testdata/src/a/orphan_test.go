package a // want `orphan_test.go holds tests but there is no orphan.go`

import "testing"

func TestOrphan(*testing.T) {}
