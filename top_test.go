package widgets

import (
	"slices"
	"testing"
)

func TestTop(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 5}, {"screw", 1}, {"washer", 5}}
	before := slices.Clone(order)
	all := Order{{"nut", 5}, {"washer", 5}, {"bolt", 2}, {"screw", 1}}
	tests := []struct {
		n    int
		want Order
	}{
		{-1, nil},
		{0, nil},
		{1, all[:1]},
		{3, all[:3]},
		{4, all},
		{5, all},
	}
	for _, tt := range tests {
		if got := order.Top(tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("Top(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
	if !slices.Equal(order, before) {
		t.Errorf("Top changed its input to %v", order)
	}
}

func TestTopStartsWithLargest(t *testing.T) {
	for _, order := range []Order{
		{{"bolt", 2}},
		{{"bolt", 2}, {"nut", 5}, {"washer", 5}},
		{{"bolt", 0}, {"nut", 0}},
	} {
		want, _ := order.Largest()
		if got := order.Top(1); len(got) != 1 || got[0] != want {
			t.Errorf("%v: Top(1) = %v, want [%v]", order, got, want)
		}
	}
}
