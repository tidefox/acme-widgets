// Package widgets prices widget orders. It is a burner project for trying Hyperion.
package widgets

import "errors"

// UnitPrice is the price of one widget, in cents.
const UnitPrice = 300

// discountQty is the smallest order that gets 10% off.
const discountQty = 100

// Price returns the price of qty widgets, in cents. Orders of discountQty
// widgets or more get 10% off the whole order.
func Price(qty int) (int, error) {
	if qty < 0 {
		return 0, errors.New("widgets: negative quantity")
	}
	total := qty * UnitPrice
	if qty >= discountQty {
		total -= total / 10
	}
	return total, nil
}
