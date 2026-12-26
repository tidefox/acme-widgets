package widgets

import (
	"cmp"
	"slices"
)

// Top returns a new order with the n lines of o that have the most widgets,
// largest first. Lines with the same quantity keep the order they were in. If n
// is above the number of lines, it returns all of them, and if n is below 1,
// none. o is not changed.
func (o Order) Top(n int) Order {
	top := slices.Clone(o)
	slices.SortStableFunc(top, func(a, b Item) int { return cmp.Compare(b.Qty, a.Qty) })
	return top[:max(0, min(n, len(top)))]
}
