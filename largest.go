package widgets

import (
	"cmp"
	"slices"
)

// Largest returns the line of o with the highest quantity and whether there is
// one. If several lines share that quantity, it returns the first. For an empty
// order, the line is the zero Item.
func (o Order) Largest() (Item, bool) {
	if len(o) == 0 {
		return Item{}, false
	}
	return slices.MaxFunc(o, func(a, b Item) int { return cmp.Compare(a.Qty, b.Qty) }), true
}
