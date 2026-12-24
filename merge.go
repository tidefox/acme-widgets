package widgets

import (
	"fmt"
	"math"
)

// Merge returns a new order with the lines of o, in order, and then the lines
// that only other has. Lines with the same name become one line with their
// quantities added. A negative quantity, or a sum that overflows int, is an
// error. Neither input is changed.
func (o Order) Merge(other Order) (Order, error) {
	var merged Order
	at := map[string]int{} // name to its line in merged
	for _, order := range []Order{o, other} {
		for _, item := range order {
			// A negative quantity could cancel out in a sum and go unnoticed.
			if item.Qty < 0 {
				return nil, fmt.Errorf("widgets: %q: negative quantity", item.Name)
			}
			i, ok := at[item.Name]
			if !ok {
				at[item.Name] = len(merged)
				merged = append(merged, item)
				continue
			}
			if item.Qty > math.MaxInt-merged[i].Qty {
				return nil, fmt.Errorf("widgets: %q: quantity overflows int", item.Name)
			}
			merged[i].Qty += item.Qty
		}
	}
	return merged, nil
}
