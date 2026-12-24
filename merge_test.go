package widgets

import (
	"math"
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	// Spare capacity would let an append to an input write into its array.
	first := append(make(Order, 0, 8), Item{"bolt", 2}, Item{"nut", 3})
	second := Order{{"washer", 1}, {"bolt", 5}}
	wantFirst, wantSecond := slices.Clone(first), slices.Clone(second)

	got, err := first.Merge(second)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Order{{"bolt", 7}, {"nut", 3}, {"washer", 1}}); !slices.Equal(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}

	// Writing to the result must not reach either input.
	for i := range got {
		got[i].Qty = -1
	}
	if !slices.Equal(first, wantFirst) || !slices.Equal(second, wantSecond) {
		t.Errorf("inputs changed to %v and %v", first, second)
	}
}

func TestMergeQuantityLimits(t *testing.T) {
	got, err := Order{{"bolt", math.MaxInt - 1}}.Merge(Order{{"bolt", 1}})
	if err != nil || !slices.Equal(got, Order{{"bolt", math.MaxInt}}) {
		t.Errorf("sum of MaxInt: got %v, %v", got, err)
	}

	for name, in := range map[string][2]Order{
		"overflow":           {{{"bolt", math.MaxInt}}, {{"bolt", 1}}},
		"negative in first":  {{{"bolt", -1}}, {{"bolt", 2}}},
		"negative in second": {{{"bolt", 2}}, {{"bolt", -1}}},
	} {
		if got, err := in[0].Merge(in[1]); err == nil || got != nil {
			t.Errorf("%s: got %v, %v, want an error and no order", name, got, err)
		}
	}
}
