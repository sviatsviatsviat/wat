package misplacedmethods

func (Foo) C() {} // want `method Foo\.C belongs in foo\.go with its class`
