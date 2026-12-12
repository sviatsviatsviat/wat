// Package a is the test data of privatedoc.
package a

import _ "embed"

// helper does something. // want `unexported declaration`
//
// Its second paragraph goes too.
func helper() {} // want `unexported declaration`

// Exported is documented.
func Exported() {
	// A body comment stays.
	helper()
}

// page is embedded. // want `unexported declaration`
//
//go:embed data.txt
var page string

//go:embed data.txt
var bare string

// limit is private. // want `unexported declaration`
const limit = 1

// Sizes of the group, one of which is exported.
const (
	Small = 1
	// large is private. // want `unexported declaration`
	large = 2
	other = 3 // trailing prose // want `unexported declaration`
)

// Every name of this group is private. // want `unexported declaration`
var (
	first, second int
)

// hidden is private. // want `unexported declaration`
type hidden struct {
	// Name is not exported either. // want `unexported declaration`
	Name string
}

// Method is on an unexported type. // want `unexported declaration`
func (h *hidden) Method() {}

// Public is documented.
type Public struct {
	// Name is documented.
	Name string
	// count is private. // want `unexported declaration`
	count int
	age   int // trailing prose // want `unexported declaration`
	//nolint:unused
	skipped int
	// #nosec G101 -- a directive
	secret string
}

// Run is documented.
func (p Public) Run() {}

// stop is private. // want `unexported declaration`
func (p Public) stop() {}

// Doer is documented.
type Doer interface {
	// Do is documented.
	Do()
	// undo is private. // want `unexported declaration`
	undo()
}

var table = []struct {
	name string // trailing prose // want `unexported declaration`
}{}

// A detached comment before a private declaration. // want `unexported declaration`

func orphaned() {} // trailing // want `unexported declaration`

// A detached comment before an exported declaration stays.

func Kept() {}

const (
	// A section heading before a private spec. // want `unexported declaration`

	first_ = 1

	// A section heading before an exported spec stays.

	Last = 2
)

// Record is documented.
type Record struct {
	// A heading before a private field. // want `unexported declaration`

	id int

	// A heading before an exported field stays.

	ID int
}

var values = []int{
	// A comment inside a literal stays.
	1,
}

//go:generate true

func generated() {}

func last() {}

// A comment after the last private declaration. // want `unexported declaration`

// nolint
func suppressed() {}

// kept is private. // want `unexported declaration`
//
// nolint // a reason
func kept() {}
