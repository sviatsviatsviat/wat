package ok

// Stack is a generic class.
type Stack[T any] struct{ items []T }

// Push adds an item.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop removes the last item.
func (s *Stack[K]) Pop() (K, bool) {
	var zero K
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}
