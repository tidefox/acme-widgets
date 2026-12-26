package widgets

import "testing"

func TestEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b Order
		want bool
	}{
		{"both empty", Order{}, Order{}, true},
		{"nil and empty", nil, Order{}, true},
		{"one empty", Order{}, Order{{"bolt", 1}}, false},
		{"same order", Order{{"bolt", 2}, {"nut", 7}}, Order{{"bolt", 2}, {"nut", 7}}, true},
		{"another order", Order{{"bolt", 2}, {"nut", 7}}, Order{{"nut", 7}, {"bolt", 2}}, true},
		{"another name", Order{{"bolt", 2}}, Order{{"nut", 2}}, false},
		{"another quantity", Order{{"bolt", 2}}, Order{{"bolt", 3}}, false},
		{"quantities swapped", Order{{"bolt", 2}, {"nut", 7}}, Order{{"bolt", 7}, {"nut", 2}}, false},
		{"extra line", Order{{"bolt", 2}}, Order{{"bolt", 2}, {"nut", 0}}, false},
		{"name twice in both", Order{{"bolt", 2}, {"nut", 1}, {"bolt", 3}}, Order{{"bolt", 3}, {"bolt", 2}, {"nut", 1}}, true},
		{"line twice in one only", Order{{"bolt", 2}, {"bolt", 2}, {"nut", 1}}, Order{{"bolt", 2}, {"nut", 1}, {"nut", 1}}, false},
		{"name twice against once", Order{{"bolt", 2}, {"bolt", 2}}, Order{{"bolt", 2}}, false},
		{"split quantity", Order{{"bolt", 2}, {"bolt", 3}}, Order{{"bolt", 5}}, false},
	}
	for _, tt := range tests {
		if got := tt.a.Equal(tt.b); got != tt.want {
			t.Errorf("%s: %v.Equal(%v) = %t, want %t", tt.name, tt.a, tt.b, got, tt.want)
		}
		if got := tt.b.Equal(tt.a); got != tt.want {
			t.Errorf("%s: %v.Equal(%v) = %t, want %t", tt.name, tt.b, tt.a, got, tt.want)
		}
	}
}
