package deadexport

import (
	"go/types"
)

// requirement is a method that a type needs so that it can be used as iface.
type requirement struct {
	iface *types.Interface
	name  string
}
