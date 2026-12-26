package widgets

// Equal reports whether o and p hold the same lines, in any order. A line is a
// name with its quantity, and a line that appears several times counts each
// time. A nil order equals an empty one.
func (o Order) Equal(p Order) bool {
	if len(o) != len(p) {
		return false
	}
	unmatched := make(map[Item]int, len(o))
	for _, item := range o {
		unmatched[item]++
	}
	for _, item := range p {
		if unmatched[item] == 0 {
			return false
		}
		unmatched[item]--
	}
	return true
}
