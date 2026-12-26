package widgets

import (
	"maps"
	"math"
	"testing"
)

func TestPack(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		sizes []int
		want  map[int]int
	}{
		{"empty", Order{}, []int{5}, map[int]int{}},
		{"nil", nil, []int{5}, map[int]int{}},
		{"all zero", Order{{"bolt", 0}}, []int{5}, map[int]int{}},
		{"lines share a box", Order{{"bolt", 2}, {"nut", 3}}, []int{5}, map[int]int{5: 1}},
		{"largest first is wrong", Order{{"bolt", 12}}, []int{9, 6}, map[int]int{6: 2}},
		{"space before boxes", Order{{"bolt", 6}}, []int{10, 3}, map[int]int{3: 2}},
		{"sizes in any order", Order{{"bolt", 751}}, []int{1000, 250, 500}, map[int]int{1000: 1}},
		{"large order", Order{{"bolt", 1_000_000_001}}, []int{3, 5}, map[int]int{5: 199_999_999, 3: 2}},
		{"largest order", Order{{"bolt", math.MaxInt}}, []int{1}, map[int]int{1: math.MaxInt}},
		{"large size", Order{{"bolt", 5}}, []int{math.MaxInt}, map[int]int{math.MaxInt: 1}},
	}
	for _, tt := range tests {
		got, err := tt.order.Pack(tt.sizes)
		if err != nil || !maps.Equal(got, tt.want) {
			t.Errorf("%s: Pack(%v) = %v, %v, want %v", tt.name, tt.sizes, got, err, tt.want)
		}
	}
}

func TestPackErrors(t *testing.T) {
	tests := []struct {
		name  string
		order Order
		sizes []int
	}{
		{"no sizes", Order{{"bolt", 1}}, nil},
		{"no sizes, empty order", nil, []int{}},
		{"size zero", Order{{"bolt", 1}}, []int{5, 0}},
		{"size negative", nil, []int{-1}},
		{"size twice", Order{{"bolt", 1}}, []int{5, 3, 5}},
		{"negative quantity", Order{{"bolt", 3}, {"nut", -1}}, []int{5}},
		{"count overflows", Order{{"bolt", math.MaxInt}, {"nut", 1}}, []int{5}},
		{"sizes too large", Order{{"bolt", 5}}, []int{math.MaxInt, math.MaxInt - 1}},
	}
	for _, tt := range tests {
		if got, err := tt.order.Pack(tt.sizes); err == nil {
			t.Errorf("%s: Pack(%v) = %v, want an error", tt.name, tt.sizes, got)
		}
	}
}

// TestPackAgainstEveryWay compares Pack with trying every number of boxes of
// every size.
func TestPackAgainstEveryWay(t *testing.T) {
	sizeSets := [][]int{{1}, {4}, {3, 5}, {6, 9}, {4, 6}, {5, 7, 11}, {6, 9, 20}, {1, 7, 10}, {4, 10, 15}}
	for _, sizes := range sizeSets {
		// The larger counts pass largest*largest, where Pack takes a shortcut.
		for count := range 150 {
			total, boxes := everyWay(count, sizes)
			got, err := Order{{"bolt", count}}.Pack(sizes)
			if err != nil {
				t.Fatalf("count %d: Pack(%v): %v", count, sizes, err)
			}
			gotTotal, gotBoxes := 0, 0
			for size, n := range got {
				gotTotal += size * n
				gotBoxes += n
			}
			if gotTotal != total || gotBoxes != boxes {
				t.Errorf("count %d: Pack(%v) = %v: holds %d in %d boxes, want %d in %d",
					count, sizes, got, gotTotal, gotBoxes, total, boxes)
			}
		}
	}
}

// everyWay returns what the best boxes for count widgets hold, and their number.
func everyWay(count int, sizes []int) (total, boxes int) {
	if count <= 0 {
		return 0, 0
	}
	if len(sizes) == 0 {
		return math.MaxInt, 0
	}
	size := sizes[0]
	total = math.MaxInt
	for n := 0; n <= (count+size-1)/size; n++ {
		rest, restBoxes := everyWay(count-n*size, sizes[1:])
		if rest == math.MaxInt {
			continue
		}
		if t, b := n*size+rest, n+restBoxes; t < total || t == total && b < boxes {
			total, boxes = t, b
		}
	}
	return total, boxes
}
