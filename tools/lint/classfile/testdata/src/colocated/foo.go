package colocated

type Foo struct{}

func (Foo) Bar() {}

type Plain struct{} // want `foo\.go holds class Foo, so type Plain belongs in its own file plain\.go`

type Iface interface{ Bar() } // want `foo\.go holds class Foo, so type Iface belongs in its own file iface\.go`

type Alias = int // want `foo\.go holds class Foo, so type Alias belongs in its own file alias\.go`

type Kind int // want `foo\.go holds class Foo, so type Kind belongs in its own file kind\.go`

func (Kind) String() string { return "" }

type Func func() // want `foo\.go holds class Foo, so type Func belongs in its own file func\.go`

type (
	Grouped struct{} // want `foo\.go holds class Foo, so type Grouped belongs in its own file grouped\.go`
	foo     int
)
