package widgets

import (
	"slices"
	"strings"
)

// Sorted returns a new order with the lines of o in name order, comparing names
// byte by byte, so upper case comes before lower case. Lines with the same name
// keep the order they were in. o is not changed.
func (o Order) Sorted() Order {
	sorted := slices.Clone(o)
	slices.SortStableFunc(sorted, func(a, b Item) int {
		return strings.Compare(a.Name, b.Name)
	})
	return sorted
}
