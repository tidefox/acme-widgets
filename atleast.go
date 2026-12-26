package widgets

import "slices"

// AtLeast returns a new order with the lines of o whose quantity is min or
// more, in order. If no line matches, the order is empty. o is not changed.
func (o Order) AtLeast(min int) Order {
	return slices.DeleteFunc(slices.Clone(o), func(item Item) bool {
		return item.Qty < min
	})
}
