package setting

// Templates builds the ordered config files for wat init. Its zero value is empty.
type Templates []*Template

// Add appends a module's completed template in registration order.
func (t *Templates) Add(file Template) {
	*t = append(*t, &file)
}
