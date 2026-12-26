package widgets

import "testing"

func TestSmallest(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		want  Item
		ok    bool
	}{
		{"empty", Order{}, Item{}, false},
		{"nil", nil, Item{}, false},
		{"one line", Order{{"bolt", 2}}, Item{"bolt", 2}, true},
		{"smallest in the middle", Order{{"bolt", 7}, {"nut", 2}, {"washer", 9}}, Item{"nut", 2}, true},
		{"smallest last", Order{{"bolt", 4}, {"nut", 3}, {"washer", 2}}, Item{"washer", 2}, true},
		{"tie", Order{{"bolt", 5}, {"nut", 2}, {"washer", 2}}, Item{"nut", 2}, true},
	}
	for _, tt := range tests {
		got, ok := tt.order.Smallest()
		if got != tt.want || ok != tt.ok {
			t.Errorf("%s: Smallest() = %v, %t, want %v, %t", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}
