package widgets

import (
	"fmt"
	"strings"
)

// Text writes the order as ParseOrder reads it: one "<name> <quantity>" line per
// item, in order, each ending in a newline. An order with no lines gives an empty
// string. An order that ParseOrder could not have made (a blank name, a space in
// a name, a name used twice or a negative quantity) is an error.
func (o Order) Text() (string, error) {
	var b strings.Builder
	seen := map[string]bool{}
	for _, item := range o {
		// Fields splits as ParseOrder does, so a name it would not keep whole is
		// caught whatever kind of white space it holds.
		fields := strings.Fields(item.Name)
		if len(fields) == 0 {
			return "", fmt.Errorf("widgets: blank name %q", item.Name)
		}
		if fields[0] != item.Name {
			return "", fmt.Errorf("widgets: %q: space in name", item.Name)
		}
		if seen[item.Name] {
			return "", fmt.Errorf("widgets: %q: name used twice", item.Name)
		}
		if item.Qty < 0 {
			return "", fmt.Errorf("widgets: %q: negative quantity", item.Name)
		}
		seen[item.Name] = true
		fmt.Fprintf(&b, "%s %d\n", item.Name, item.Qty)
	}
	return b.String(), nil
}
