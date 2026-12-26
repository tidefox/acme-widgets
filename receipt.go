package widgets

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const totalLabel = "Total"

// Receipt returns one row per line of the order, in the order given, with its
// name, quantity and price, and then a row with the number of widgets and the
// total price. The row of a line that got the discount ends in " *". Every row
// ends in a newline.
func (o Order) Receipt() (string, error) {
	// Count goes first: pricing fails long before the count overflows, and
	// would hide that error.
	count, err := o.Count()
	if err != nil {
		return "", err
	}
	prices, total, err := o.price()
	if err != nil {
		return "", err
	}
	// No quantity or price is negative, so each sum is the widest of its column.
	nameWidth, qtyWidth := len(totalLabel), len(strconv.Itoa(count))
	for _, item := range o {
		nameWidth = max(nameWidth, utf8.RuneCountInString(item.Name))
	}
	priceWidth := len(amount(total))

	var b strings.Builder
	for i, item := range o {
		mark := ""
		if item.Qty >= discountQty {
			mark = " *"
		}
		fmt.Fprintf(&b, "%-*s  %*d  %*s%s\n", nameWidth, item.Name, qtyWidth, item.Qty, priceWidth, amount(prices[i]), mark)
	}
	fmt.Fprintf(&b, "%-*s  %*d  %*s\n", nameWidth, totalLabel, qtyWidth, count, priceWidth, amount(total))
	return b.String(), nil
}

// amount writes a non-negative number of cents as units with two decimals.
func amount(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
