package widgets

import "slices"

// NonEmpty returns a new order with the lines of o whose quantity is not 0, in
// order. If every line has quantity 0, the order is empty. o is not changed.
func (o Order) NonEmpty() Order {
	return slices.DeleteFunc(slices.Clone(o), func(item Item) bool {
		return item.Qty == 0
	})
}
