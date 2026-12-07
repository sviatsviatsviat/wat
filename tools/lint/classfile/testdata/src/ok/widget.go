package ok

// Widget is a class: a struct with methods, in widget.go.
type Widget struct{ n int }

// Count returns the count.
func (w Widget) Count() int { return w.n }

// Reset clears the count.
func (w *Widget) Reset() { w.n = 0 }

// Make is a function; functions, constants and variables go anywhere.
func Make() Widget { return Widget{} }

const limit = 3

var shared = limit
