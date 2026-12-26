package widgets

import (
	"fmt"
	"slices"
)

// Split cuts o into orders that each hold at most limit widgets. Lines keep
// their order, and each order is filled before the next is started, so a line
// is cut wherever an order fills up. A line with no widgets is kept. An order
// with no lines gives no orders. A limit below 1 or a negative quantity is an
// error. o is not changed.
func (o Order) Split(limit int) ([]Order, error) {
	if limit < 1 {
		return nil, fmt.Errorf("widgets: limit %d is below 1", limit)
	}
	// Check every line first: a large line before a bad one could make many
	// orders only for them to be thrown away.
	if i := slices.IndexFunc(o, func(item Item) bool { return item.Qty < 0 }); i >= 0 {
		return nil, fmt.Errorf("widgets: %q: negative quantity", o[i].Name)
	}

	var orders []Order
	room := 0 // widgets the last order can still take
	for _, item := range o {
		left := item.Qty
		// A line with no widgets takes no room, so it joins even a full order.
		for {
			if len(orders) == 0 || (room == 0 && left > 0) {
				orders = append(orders, nil)
				room = limit
			}
			take := min(left, room)
			last := len(orders) - 1
			orders[last] = append(orders[last], Item{Name: item.Name, Qty: take})
			left -= take
			room -= take
			if left == 0 {
				break
			}
		}
	}
	return orders, nil
}
