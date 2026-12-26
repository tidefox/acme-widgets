package widgets

import "fmt"

// ChangeKind says how a name differs between two orders.
type ChangeKind int

const (
	// Added is a name that only the second order has.
	Added ChangeKind = iota + 1
	// Removed is a name that only the first order has.
	Removed
	// Changed is a name that both orders have, with different quantities.
	Changed
)

// Change is one name that differs between two orders. Old is zero for an added
// name and New is zero for a removed one. A line may itself have a quantity of
// zero, so use Kind to tell these apart.
type Change struct {
	Name     string
	Kind     ChangeKind
	Old, New int
}

// Diff returns the changes that lead from o to other, comparing lines by name:
// first the removed and changed names in the order of o, then the added names in
// the order of other. Orders with the same names and quantities give no change,
// however their lines are arranged. A name used twice in either order is an
// error.
func (o Order) Diff(other Order) ([]Change, error) {
	before, err := o.quantities()
	if err != nil {
		return nil, err
	}
	after, err := other.quantities()
	if err != nil {
		return nil, err
	}

	var changes []Change
	for _, item := range o {
		qty, ok := after[item.Name]
		switch {
		case !ok:
			changes = append(changes, Change{Name: item.Name, Kind: Removed, Old: item.Qty})
		case qty != item.Qty:
			changes = append(changes, Change{Name: item.Name, Kind: Changed, Old: item.Qty, New: qty})
		}
	}
	for _, item := range other {
		if _, ok := before[item.Name]; !ok {
			changes = append(changes, Change{Name: item.Name, Kind: Added, New: item.Qty})
		}
	}
	return changes, nil
}

// quantities maps each name of the order to its quantity.
func (o Order) quantities() (map[string]int, error) {
	qtys := make(map[string]int, len(o))
	for _, item := range o {
		if _, ok := qtys[item.Name]; ok {
			return nil, fmt.Errorf("widgets: name %q used twice", item.Name)
		}
		qtys[item.Name] = item.Qty
	}
	return qtys, nil
}
