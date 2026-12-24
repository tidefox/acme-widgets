package widgets

import "slices"

// Without returns a new order with the lines of o, in order, except any of that
// name. A name that is not there gives an equal order. o is not changed.
func (o Order) Without(name string) Order {
	return slices.DeleteFunc(slices.Clone(o), func(item Item) bool {
		return item.Name == name
	})
}
