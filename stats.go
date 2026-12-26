package widgets

import (
	"errors"
	"fmt"
	"slices"
)

// Stats says how the quantities of an order are spread.
type Stats struct {
	Min    int // the smallest quantity
	Max    int // the largest quantity
	Median int // the middle quantity; of an even number, the lower of the two
	Lines  int // the number of lines
}

// Stats returns how the quantities of o are spread. An empty order, or a
// negative quantity, is an error. o is not changed.
func (o Order) Stats() (Stats, error) {
	if len(o) == 0 {
		return Stats{}, errors.New("widgets: stats of an empty order")
	}
	qtys := make([]int, len(o))
	for i, item := range o {
		if item.Qty < 0 {
			return Stats{}, fmt.Errorf("widgets: %q: negative quantity", item.Name)
		}
		qtys[i] = item.Qty
	}
	slices.Sort(qtys)
	return Stats{
		Min:    qtys[0],
		Max:    qtys[len(qtys)-1],
		Median: qtys[(len(qtys)-1)/2],
		Lines:  len(qtys),
	}, nil
}
