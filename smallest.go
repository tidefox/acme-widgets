package widgets

import (
	"cmp"
	"slices"
)

// Smallest returns the line of o with the lowest quantity and whether there is
// one. If several lines share that quantity, it returns the first. For an empty
// order, the line is the zero Item.
func (o Order) Smallest() (Item, bool) {
	if len(o) == 0 {
		return Item{}, false
	}
	return slices.MinFunc(o, func(a, b Item) int { return cmp.Compare(a.Qty, b.Qty) }), true
}
