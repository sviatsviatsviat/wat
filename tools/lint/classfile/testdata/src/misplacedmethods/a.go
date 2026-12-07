package misplacedmethods

type Foo struct{} // want `class Foo belongs in foo\.go, not a\.go`

func (Foo) A() {}
