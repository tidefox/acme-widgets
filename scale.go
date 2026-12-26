package widgets

import (
	"fmt"
	"math"
	"slices"
)

// Scale returns a copy of o with every quantity multiplied by times. A times
// below 1, a negative quantity, or a product that overflows int, is an error. o
// is not changed.
func (o Order) Scale(times int) (Order, error) {
	if times < 1 {
		return nil, fmt.Errorf("widgets: scale by %d: want at least 1", times)
	}
	scaled := slices.Clone(o)
	for i, item := range scaled {
		if item.Qty < 0 {
			return nil, fmt.Errorf("widgets: %q: negative quantity", item.Name)
		}
		if item.Qty > math.MaxInt/times {
			return nil, fmt.Errorf("widgets: %q: quantity overflows int", item.Name)
		}
		scaled[i].Qty *= times
	}
	return scaled, nil
}
