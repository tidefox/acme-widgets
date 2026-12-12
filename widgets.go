// Package widgets prices widget orders. It is a burner project for trying Hyperion.
package widgets

import "errors"

// UnitPrice is the price of one widget, in cents.
const UnitPrice = 250

// Price returns the price of qty widgets, in cents.
func Price(qty int) (int, error) {
	if qty < 0 {
		return 0, errors.New("widgets: negative quantity")
	}
	return qty * UnitPrice, nil
}
