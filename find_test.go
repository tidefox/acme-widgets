package widgets

import "testing"

func TestFind(t *testing.T) {
	order := Order{{"bolt", 3}, {"nut", 0}}
	tests := []struct {
		name  string
		order Order
		find  string
		want  Item
		found bool
	}{
		{name: "hit", order: order, find: "nut", want: Item{"nut", 0}, found: true},
		{name: "miss", order: order, find: "gear"},
		{name: "other case", order: order, find: "Bolt"},
		{name: "part of a name", order: order, find: "bol"},
		{name: "surrounding space", order: order, find: " bolt "},
		{name: "empty order", order: nil, find: "bolt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := tt.order.Find(tt.find)
			if got != tt.want || found != tt.found {
				t.Errorf("Find(%q) = %v, %t; want %v, %t", tt.find, got, found, tt.want, tt.found)
			}
		})
	}
}
