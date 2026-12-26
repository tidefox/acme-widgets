package widgets

import (
	"math"
	"slices"
	"testing"
)

func TestScale(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		times int
		want  Order
		err   bool
	}{
		{"nil", nil, 3, nil, false},
		{"empty", Order{}, 3, Order{}, false},
		{"several lines", Order{{"bolt", 2}, {"nut", 0}, {"washer", 5}}, 3, Order{{"bolt", 6}, {"nut", 0}, {"washer", 15}}, false},
		{"by one", Order{{"bolt", 2}, {"nut", math.MaxInt}}, 1, Order{{"bolt", 2}, {"nut", math.MaxInt}}, false},
		{"largest product", Order{{"bolt", math.MaxInt / 2}}, 2, Order{{"bolt", math.MaxInt - 1}}, false},
		{"by zero", Order{{"bolt", 2}}, 0, nil, true},
		{"by a negative", Order{{"bolt", 2}}, -1, nil, true},
		{"by zero, empty order", Order{}, 0, nil, true},
		{"negative quantity", Order{{"bolt", 2}, {"nut", -1}}, 2, nil, true},
		{"negative quantity by one", Order{{"bolt", -1}}, 1, nil, true},
		{"overflow", Order{{"bolt", 2}, {"nut", math.MaxInt/2 + 1}}, 2, nil, true},
	}
	for _, tt := range tests {
		before := slices.Clone(tt.order)
		got, err := tt.order.Scale(tt.times)
		if !slices.Equal(got, tt.want) || (err != nil) != tt.err {
			t.Errorf("%s: Scale(%d) = %v, %v, want %v, error %t", tt.name, tt.times, got, err, tt.want, tt.err)
		}
		// Writing to the result must not reach the input either.
		for i := range got {
			got[i].Qty = -100
		}
		if !slices.Equal(tt.order, before) {
			t.Errorf("%s: input changed to %v, want %v", tt.name, tt.order, before)
		}
	}
}
