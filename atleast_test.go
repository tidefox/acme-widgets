package widgets

import (
	"slices"
	"testing"
)

func TestAtLeast(t *testing.T) {
	order := Order{{"bolt", 5}, {"nut", 2}, {"washer", 9}}
	tests := []struct {
		name  string
		order Order
		min   int
		want  Order
	}{
		{"below all", order, 1, order},
		{"at the smallest", order, 2, order},
		{"between", order, 3, Order{{"bolt", 5}, {"washer", 9}}},
		{"at one in the middle", order, 5, Order{{"bolt", 5}, {"washer", 9}}},
		{"at the largest", order, 9, Order{{"washer", 9}}},
		{"above all", order, 10, Order{}},
		{"empty", Order{}, 1, Order{}},
		{"nil", nil, 1, Order{}},
	}
	for _, tt := range tests {
		if got := tt.order.AtLeast(tt.min); !slices.Equal(got, tt.want) {
			t.Errorf("%s: AtLeast(%d) = %v, want %v", tt.name, tt.min, got, tt.want)
		}
	}
}

func TestAtLeastLeavesInput(t *testing.T) {
	order := Order{{"bolt", 5}, {"nut", 2}, {"washer", 9}}
	want := slices.Clone(order)
	got := order.AtLeast(3)
	if !slices.Equal(order, want) {
		t.Errorf("order after AtLeast = %v, want %v", order, want)
	}
	got[0].Qty = 100
	if !slices.Equal(order, want) {
		t.Errorf("order after changing the result = %v, want %v", order, want)
	}
}
