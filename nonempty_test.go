package widgets

import (
	"slices"
	"testing"
)

func TestNonEmpty(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		want  Order
	}{
		{"no zeros", Order{{"bolt", 5}, {"nut", 2}}, Order{{"bolt", 5}, {"nut", 2}}},
		{"zeros among others", Order{{"nut", 0}, {"washer", 9}, {"screw", 0}, {"bolt", 5}, {"pin", 0}}, Order{{"washer", 9}, {"bolt", 5}}},
		{"all zero", Order{{"bolt", 0}, {"nut", 0}}, Order{}},
		{"empty", Order{}, Order{}},
		{"nil", nil, Order{}},
	}
	for _, tt := range tests {
		input := slices.Clone(tt.order)
		got := input.NonEmpty()
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: NonEmpty() = %v, want %v", tt.name, got, tt.want)
		}
		if !slices.Equal(input, tt.order) {
			t.Errorf("%s: order after NonEmpty = %v, want %v", tt.name, input, tt.order)
		}
		// Changing the result must not reach the input either.
		for i := range got {
			got[i].Qty = 100
		}
		if !slices.Equal(input, tt.order) {
			t.Errorf("%s: order after changing the result = %v, want %v", tt.name, input, tt.order)
		}
	}
}
