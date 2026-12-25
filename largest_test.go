package widgets

import "testing"

func TestLargest(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		want  Item
		ok    bool
	}{
		{"empty", Order{}, Item{}, false},
		{"nil", nil, Item{}, false},
		{"one line", Order{{"bolt", 2}}, Item{"bolt", 2}, true},
		{"largest in the middle", Order{{"bolt", 2}, {"nut", 7}, {"washer", 1}}, Item{"nut", 7}, true},
		{"largest last", Order{{"bolt", 2}, {"nut", 3}, {"washer", 4}}, Item{"washer", 4}, true},
		{"tie", Order{{"bolt", 2}, {"nut", 5}, {"washer", 5}}, Item{"nut", 5}, true},
		{"all zero", Order{{"bolt", 0}, {"nut", 0}}, Item{"bolt", 0}, true},
	}
	for _, tt := range tests {
		got, ok := tt.order.Largest()
		if got != tt.want || ok != tt.ok {
			t.Errorf("%s: Largest() = %v, %t, want %v, %t", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}
