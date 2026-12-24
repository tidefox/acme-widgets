package widgets

import "slices"

// Find returns the line of o with exactly that name and whether there is one.
// If several lines have the name, it returns the first. Without a match, the
// line is the zero Item.
func (o Order) Find(name string) (Item, bool) {
	i := slices.IndexFunc(o, func(item Item) bool { return item.Name == name })
	if i < 0 {
		return Item{}, false
	}
	return o[i], true
}
