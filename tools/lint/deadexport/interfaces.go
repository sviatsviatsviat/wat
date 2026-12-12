package deadexport

import (
	"go/types"
)

type requirement struct {
	iface *types.Interface
	name  string
}
