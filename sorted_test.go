package widgets

import (
	"slices"
	"testing"
)

func TestSortedEmpty(t *testing.T) {
	for _, order := range []Order{nil, {}} {
		if got := order.Sorted(); len(got) != 0 {
			t.Errorf("%#v.Sorted() = %v, want an empty order", order, got)
		}
	}
}

func TestSorted(t *testing.T) {
	order := Order{{"washer", 1}, {"bolt", 2}, {"nut", 3}}
	want := slices.Clone(order)

	got := order.Sorted()
	if sorted := (Order{{"bolt", 2}, {"nut", 3}, {"washer", 1}}); !slices.Equal(got, sorted) {
		t.Errorf("Sorted = %v, want %v", got, sorted)
	}

	// Writing to the result must not reach the input.
	for i := range got {
		got[i].Qty = -1
	}
	if !slices.Equal(order, want) {
		t.Errorf("input changed to %v", order)
	}
}
