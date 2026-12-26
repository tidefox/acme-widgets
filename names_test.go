package widgets

import (
	"slices"
	"testing"
)

func TestNames(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		want  []string
	}{
		{"empty", Order{}, nil},
		{"nil", nil, nil},
		{"order of the lines", Order{{"nut", 7}, {"bolt", 2}, {"washer", 0}}, []string{"nut", "bolt", "washer"}},
	}
	for _, tt := range tests {
		if got := tt.order.Names(); !slices.Equal(got, tt.want) {
			t.Errorf("%s: Names() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestNamesSharesNothing(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 7}}
	names := order.Names()

	names[0] = "screw"
	if order[0].Name != "bolt" {
		t.Errorf("changing the result changed the order: %v", order)
	}

	order[1].Name = "washer"
	if names[1] != "nut" {
		t.Errorf("changing the order changed the result: %q", names)
	}
}
