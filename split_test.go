package widgets

import (
	"math"
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	order := Order{{"bolt", 2}, {"nut", 7}, {"washer", 1}}
	want := []Order{
		{{"bolt", 2}, {"nut", 1}},
		{{"nut", 3}},
		{{"nut", 3}},
		{{"washer", 1}},
	}
	got, err := order.Split(3)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got, want, slices.Equal[Order]) {
		t.Errorf("Split(3) = %v, want %v", got, want)
	}
}

func TestSplitOverManyLimits(t *testing.T) {
	// Lines with no widgets sit first, after a line that can fill an order, and last.
	order := Order{{"cap", 0}, {"bolt", 4}, {"pin", 0}, {"nut", 11}, {"washer", 1}, {"screw", 6}, {"clip", 0}}
	original := slices.Clone(order)
	const count = 22

	for limit := 1; limit <= count+2; limit++ {
		pieces, err := order.Split(limit)
		if err != nil {
			t.Fatalf("Split(%d): %v", limit, err)
		}
		// Every order but the last is full, so there are as few as can be.
		if want := (count + limit - 1) / limit; len(pieces) != want {
			t.Errorf("Split(%d) gave %d orders, want %d", limit, len(pieces), want)
		}
		var merged Order
		for _, piece := range pieces {
			if n, err := piece.Count(); err != nil || n > limit {
				t.Errorf("Split(%d): order %v holds %d, %v", limit, piece, n, err)
			}
			if merged, err = merged.Merge(piece); err != nil {
				t.Fatalf("Split(%d): merging: %v", limit, err)
			}
		}
		if !slices.Equal(merged, original) {
			t.Errorf("Split(%d) merges to %v, want %v", limit, merged, original)
		}

		// Writing to the result must not reach the input.
		for _, piece := range pieces {
			for i := range piece {
				piece[i].Qty = -1
			}
		}
		if !slices.Equal(order, original) {
			t.Fatalf("Split(%d) changed the input to %v", limit, order)
		}
	}
}

func TestSplitEdges(t *testing.T) {
	for name, c := range map[string]struct {
		order Order
		limit int
		want  []Order
	}{
		"no lines":        {nil, 1, nil},
		"only empty line": {Order{{"bolt", 0}}, 1, []Order{{{"bolt", 0}}}},
		"largest ints":    {Order{{"bolt", math.MaxInt}}, math.MaxInt, []Order{{{"bolt", math.MaxInt}}}},
		"count over int": {
			Order{{"bolt", math.MaxInt}, {"nut", math.MaxInt}}, math.MaxInt,
			[]Order{{{"bolt", math.MaxInt}}, {{"nut", math.MaxInt}}},
		},
	} {
		got, err := c.order.Split(c.limit)
		if err != nil || !slices.EqualFunc(got, c.want, slices.Equal[Order]) {
			t.Errorf("%s: got %v, %v, want %v", name, got, err, c.want)
		}
	}
}

func TestSplitErrors(t *testing.T) {
	for name, c := range map[string]struct {
		order Order
		limit int
	}{
		"limit 0":                   {Order{{"bolt", 1}}, 0},
		"negative limit":            {Order{{"bolt", 1}}, -1},
		"limit 0, no lines":         {nil, 0},
		"negative quantity":         {Order{{"bolt", -1}}, 5},
		"negative after large line": {Order{{"bolt", math.MaxInt}, {"nut", -1}}, 1},
	} {
		if got, err := c.order.Split(c.limit); err == nil || got != nil {
			t.Errorf("%s: got %v, %v, want an error and no orders", name, got, err)
		}
	}
}
