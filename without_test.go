package widgets

import (
	"slices"
	"testing"
)

func TestWithout(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 3}, {"washer", 1}}
	before := slices.Clone(order)

	got := order.Without("nut")
	if want := (Order{{"bolt", 2}, {"washer", 1}}); !slices.Equal(got, want) {
		t.Errorf("Without(nut) = %v, want %v", got, want)
	}

	// Writing to the result must not reach the order it came from.
	for i := range got {
		got[i].Qty = -1
	}
	if !slices.Equal(order, before) {
		t.Errorf("order changed to %v", order)
	}
}

func TestWithoutMissingName(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 3}}
	got := order.Without("washer")
	if !slices.Equal(got, order) {
		t.Errorf("Without(washer) = %v, want %v", got, order)
	}

	// Equal, but still a new order.
	got[0].Qty = 9
	if order[0].Qty != 2 {
		t.Errorf("order changed to %v", order)
	}
}
