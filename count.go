package widgets

import (
	"errors"
	"fmt"
	"math"
)

// Count returns how many widgets the order holds: the sum of its quantities. A
// negative quantity, or a sum that overflows int, is an error.
func (o Order) Count() (int, error) {
	count := 0
	for _, item := range o {
		if item.Qty < 0 {
			return 0, fmt.Errorf("widgets: %q: negative quantity", item.Name)
		}
		if item.Qty > math.MaxInt-count {
			return 0, errors.New("widgets: order count overflows int")
		}
		count += item.Qty
	}
	return count, nil
}
