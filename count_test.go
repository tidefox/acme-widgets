package widgets

import (
	"math"
	"testing"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name    string
		order   Order
		want    int
		wantErr bool
	}{
		{name: "empty", order: nil, want: 0},
		{name: "several lines", order: Order{{"bolt", 3}, {"nut", 0}, {"gear", 120}}, want: 123},
		{name: "largest int", order: Order{{"bolt", math.MaxInt - 1}, {"nut", 1}}, want: math.MaxInt},
		{name: "overflow", order: Order{{"bolt", math.MaxInt}, {"nut", 1}}, wantErr: true},
		{name: "negative", order: Order{{"bolt", 3}, {"nut", -1}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.order.Count()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Count() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Count() = %d, want %d", got, tt.want)
			}
		})
	}
}
