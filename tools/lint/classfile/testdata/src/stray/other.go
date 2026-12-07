package stray

func (f *Foo) Baz() {} // want `method Foo\.Baz belongs in foo\.go with its class`

func (Foo) Qux() {} // want `method Foo\.Qux belongs in foo\.go with its class`
