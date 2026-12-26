package widgets

// Names returns the names of o's lines, in the order of the lines. The result
// shares nothing with o.
func (o Order) Names() []string {
	names := make([]string, len(o))
	for i, item := range o {
		names[i] = item.Name
	}
	return names
}
