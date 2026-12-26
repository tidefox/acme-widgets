package widgets

import (
	"errors"
	"fmt"
	"slices"
)

// maxPackTable bounds the memory Pack uses.
const maxPackTable = 1 << 24

// Pack returns how many boxes of each size hold every widget of the order. It
// leaves the least empty space, and of the ways that do, uses the fewest boxes.
// Widgets of different lines may share a box. A size with no box is left out, so
// an empty order gives an empty map.
//
// No sizes, a size below 1, a size given twice, a negative quantity, or a count
// that overflows int, is an error. So are sizes too large to work out: it takes
// both a large order and a large size, after dividing the sizes by their
// greatest common divisor.
func (o Order) Pack(sizes []int) (map[int]int, error) {
	if len(sizes) == 0 {
		return nil, errors.New("widgets: no box sizes")
	}
	sorted := slices.Clone(sizes)
	slices.Sort(sorted)
	if sorted[0] < 1 {
		return nil, fmt.Errorf("widgets: box size %d is below 1", sorted[0])
	}
	unit := 0 // greatest common divisor of the sizes
	for i, size := range sorted {
		if i > 0 && size == sorted[i-1] {
			return nil, fmt.Errorf("widgets: box size %d given twice", size)
		}
		for rest := size; rest != 0; {
			unit, rest = rest, unit%rest
		}
	}
	count, err := o.Count()
	if err != nil {
		return nil, err
	}
	boxes := map[int]int{}
	if count == 0 {
		return boxes, nil
	}

	// Every set of boxes holds a multiple of unit, so work in units.
	need := (count-1)/unit + 1
	largest := sorted[len(sorted)-1] / unit
	// The best way never has largest or more smaller boxes: some of them would
	// add up to a multiple of largest, and fewer largest boxes would replace
	// them. So all but about largest*largest of a big order goes in the largest.
	if bulk := need/largest - largest; bulk > 0 {
		boxes[largest*unit] = bulk
		need -= bulk * largest
	}
	if need > maxPackTable-largest {
		return nil, errors.New("widgets: box sizes are too large for this order")
	}

	// fewest[n] is the fewest boxes holding exactly n units, or 0 if none do,
	// and last[n] is the size of one of them. The best total is below
	// need+largest, as the largest boxes alone come that close.
	fewest := make([]int32, need+largest)
	last := make([]int32, need+largest)
	for n := 1; n < len(fewest); n++ {
		for _, size := range sorted {
			s := size / unit
			if s > n {
				break
			}
			if rest := n - s; (rest == 0 || fewest[rest] > 0) && (fewest[n] == 0 || fewest[rest]+1 < fewest[n]) {
				fewest[n] = fewest[rest] + 1
				last[n] = int32(s)
			}
		}
	}
	total := need
	for fewest[total] == 0 {
		total++
	}
	for n := total; n > 0; n -= int(last[n]) {
		boxes[int(last[n])*unit]++
	}
	return boxes, nil
}
