package misnamed

type Foo struct{} // want `class Foo belongs in foo\.go, not a\.go`

func (Foo) Bar() {}

type Gen[T any] struct{ v T } // want `class Gen belongs in gen\.go, not a\.go`

func (g *Gen[T]) Get() T { return g.v }

type Marker struct{} // want `class Marker belongs in marker\.go, not a\.go`

func (*Marker) Mark() {}
