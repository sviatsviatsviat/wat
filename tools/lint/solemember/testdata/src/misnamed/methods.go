package misnamed

func (s Stack[T]) Len() int { return len(s) } // want `Stack is the only member of methods.go, so it belongs in stack.go`

func (s Stack[T]) Empty() bool { return len(s) == 0 }
