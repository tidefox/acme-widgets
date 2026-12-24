package widgets

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const totalLabel = "Total"

// Receipt returns one row per line of the order, in the order given, with its
// name, quantity and price, and then a row with the total. Every row ends in a
// newline.
func (o Order) Receipt() (string, error) {
	prices, total, err := o.price()
	if err != nil {
		return "", err
	}
	nameWidth, qtyWidth := len(totalLabel), 0
	for _, item := range o {
		nameWidth = max(nameWidth, utf8.RuneCountInString(item.Name))
		qtyWidth = max(qtyWidth, len(strconv.Itoa(item.Qty)))
	}
	// No price is negative, so the total is the widest of them.
	priceWidth := len(amount(total))

	var b strings.Builder
	for i, item := range o {
		fmt.Fprintf(&b, "%-*s  %*d  %*s\n", nameWidth, item.Name, qtyWidth, item.Qty, priceWidth, amount(prices[i]))
	}
	fmt.Fprintf(&b, "%-*s  %*s  %*s\n", nameWidth, totalLabel, qtyWidth, "", priceWidth, amount(total))
	return b.String(), nil
}

// amount writes a non-negative number of cents as units with two decimals.
func amount(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
