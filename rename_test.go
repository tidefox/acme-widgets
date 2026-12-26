package widgets

import (
	"slices"
	"testing"
)

func TestRename(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 7}, {"washer", 1}}
	tests := []struct {
		name     string
		order    Order
		from, to string
		want     Order // nil means an error
	}{
		{"first line", order, "bolt", "screw", Order{{"screw", 2}, {"nut", 7}, {"washer", 1}}},
		{"middle line", order, "nut", "screw", Order{{"bolt", 2}, {"screw", 7}, {"washer", 1}}},
		{"last line", order, "washer", "screw", Order{{"bolt", 2}, {"nut", 7}, {"screw", 1}}},
		{"same name", order, "nut", "nut", order},
		{"not in the order", order, "screw", "rivet", nil},
		{"empty order", Order{}, "bolt", "screw", nil},
		{"nil order", nil, "bolt", "screw", nil},
		{"name of an earlier line", order, "nut", "bolt", nil},
		{"name of a later line", order, "nut", "washer", nil},
		{"empty new name", order, "nut", "", nil},
		{"blank new name", order, "nut", " \t", nil},
		{"space inside", order, "nut", "lock nut", nil},
		{"space before", order, "nut", " screw", nil},
		{"space after", order, "nut", "screw ", nil},
		{"newline", order, "nut", "lock\nnut", nil},
	}
	for _, tt := range tests {
		before := slices.Clone(tt.order)
		got, err := tt.order.Rename(tt.from, tt.to)
		if (err != nil) != (tt.want == nil) || !slices.Equal(got, tt.want) {
			t.Errorf("%s: Rename(%q, %q) = %v, %v, want %v", tt.name, tt.from, tt.to, got, err, tt.want)
		}
		if !slices.Equal(tt.order, before) {
			t.Errorf("%s: input changed to %v, was %v", tt.name, tt.order, before)
		}
	}
}
