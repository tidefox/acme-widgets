package widgets

import (
	"fmt"
	"slices"
	"strings"
)

// Rename returns a copy of o with the line named from called to instead, in the
// same place. If several lines are named from, it renames the first. It is an
// error if no line is named from, or if to is blank, holds a space or is the
// name of another line. o is not changed.
func (o Order) Rename(from, to string) (Order, error) {
	i := slices.IndexFunc(o, func(item Item) bool { return item.Name == from })
	if i < 0 {
		return nil, fmt.Errorf("widgets: %q: not in the order", from)
	}
	// Fields splits as ParseOrder does, so this catches any kind of white space.
	fields := strings.Fields(to)
	if len(fields) == 0 {
		return nil, fmt.Errorf("widgets: blank name %q", to)
	}
	if fields[0] != to {
		return nil, fmt.Errorf("widgets: %q: space in name", to)
	}
	for j, item := range o {
		if j != i && item.Name == to {
			return nil, fmt.Errorf("widgets: %q: name used twice", to)
		}
	}
	renamed := slices.Clone(o)
	renamed[i].Name = to
	return renamed, nil
}
