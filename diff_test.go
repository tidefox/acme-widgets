package widgets

import (
	"slices"
	"testing"
)

func TestDiff(t *testing.T) {
	for name, tc := range map[string]struct {
		first, second Order
		want          []Change
	}{
		"every kind together": {
			first:  Order{{"bolt", 2}, {"nut", 3}, {"screw", 4}, {"pin", 1}},
			second: Order{{"washer", 1}, {"screw", 4}, {"pin", 6}, {"rivet", 8}, {"bolt", 1}},
			want: []Change{
				{Name: "bolt", Kind: Changed, Old: 2, New: 1},
				{Name: "nut", Kind: Removed, Old: 3},
				{Name: "pin", Kind: Changed, Old: 1, New: 6},
				{Name: "washer", Kind: Added, New: 1},
				{Name: "rivet", Kind: Added, New: 8},
			},
		},
		"zero quantities": {
			first:  Order{{"bolt", 0}, {"nut", 0}},
			second: Order{{"nut", 2}, {"pin", 0}},
			want: []Change{
				{Name: "bolt", Kind: Removed},
				{Name: "nut", Kind: Changed, New: 2},
				{Name: "pin", Kind: Added},
			},
		},
		"equal":            {first: Order{{"bolt", 2}, {"nut", 3}}, second: Order{{"bolt", 2}, {"nut", 3}}},
		"other line order": {first: Order{{"bolt", 2}, {"nut", 3}}, second: Order{{"nut", 3}, {"bolt", 2}}},
		"both empty":       {},
	} {
		got, err := tc.first.Diff(tc.second)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, %v, want %v", name, got, err, tc.want)
		}
	}
}

func TestDiffNameUsedTwice(t *testing.T) {
	twice := Order{{"bolt", 1}, {"bolt", 1}}
	for name, in := range map[string][2]Order{
		"in first":  {twice, {{"bolt", 1}}},
		"in second": {{{"bolt", 1}}, twice},
		"in both":   {twice, twice},
	} {
		if got, err := in[0].Diff(in[1]); err == nil || got != nil {
			t.Errorf("%s: got %v, %v, want an error and no changes", name, got, err)
		}
	}
}
