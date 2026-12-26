package widgets

import (
	"slices"
	"testing"
)

func TestStats(t *testing.T) {
	for name, tc := range map[string]struct {
		order Order
		want  Stats
	}{
		"one line":   {Order{{"bolt", 4}}, Stats{Min: 4, Max: 4, Median: 4, Lines: 1}},
		"odd lines":  {Order{{"bolt", 9}, {"nut", 0}, {"washer", 5}}, Stats{Min: 0, Max: 9, Median: 5, Lines: 3}},
		"even lines": {Order{{"bolt", 8}, {"nut", 1}, {"washer", 6}, {"screw", 3}}, Stats{Min: 1, Max: 8, Median: 3, Lines: 4}},
	} {
		before := slices.Clone(tc.order)
		got, err := tc.order.Stats()
		if err != nil || got != tc.want {
			t.Errorf("%s: Stats = %+v, %v, want %+v", name, got, err, tc.want)
		}
		if !slices.Equal(tc.order, before) {
			t.Errorf("%s: order changed to %v", name, tc.order)
		}
	}
}

func TestStatsErrors(t *testing.T) {
	for name, order := range map[string]Order{
		"nil":      nil,
		"empty":    {},
		"negative": {{"bolt", 2}, {"nut", -1}},
	} {
		if got, err := order.Stats(); err == nil || got != (Stats{}) {
			t.Errorf("%s: Stats = %+v, %v, want an error and no stats", name, got, err)
		}
	}
}
