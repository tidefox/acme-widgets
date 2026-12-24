package widgets

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Item is one line of an order.
type Item struct {
	Name string
	Qty  int
}

// Order is the lines of an order, in the order given.
type Order []Item

// ParseOrder reads one item per line as "<name> <quantity>". A name is a single
// word and may appear only once. Blank lines are ignored. Errors give the line
// number, counting from 1 and including blank lines.
func ParseOrder(text string) (Order, error) {
	var order Order
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		item, err := parseItem(fields)
		if err == nil && seen[item.Name] {
			err = fmt.Errorf("name %q used twice", item.Name)
		}
		if err != nil {
			return nil, fmt.Errorf("widgets: line %d: %w", i+1, err)
		}
		seen[item.Name] = true
		order = append(order, item)
	}
	return order, nil
}

// parseItem reads the fields of one non-blank line.
func parseItem(fields []string) (Item, error) {
	if len(fields) == 1 {
		// A lone number is a quantity without a name.
		if _, err := strconv.Atoi(fields[0]); err == nil {
			return Item{}, errors.New("missing name")
		}
		return Item{}, errors.New("missing quantity")
	}
	if len(fields) > 2 {
		return Item{}, errors.New(`want "<name> <quantity>"`)
	}
	qty, err := strconv.Atoi(fields[1])
	if err != nil {
		return Item{}, fmt.Errorf("bad quantity %q", fields[1])
	}
	if qty < 0 {
		return Item{}, fmt.Errorf("negative quantity %d", qty)
	}
	return Item{Name: fields[0], Qty: qty}, nil
}

// Total returns the price of the order, in cents. Each line is priced on its
// own, so a discount depends on that line's quantity only.
func (o Order) Total() (int, error) {
	_, total, err := o.price()
	return total, err
}

// price returns the price of each line and their sum, in cents.
func (o Order) price() ([]int, int, error) {
	prices := make([]int, len(o))
	total := 0
	for i, item := range o {
		// Price does not check that qty*UnitPrice fits in an int.
		if item.Qty > math.MaxInt/UnitPrice {
			return nil, 0, fmt.Errorf("widgets: %q: price overflows int", item.Name)
		}
		p, err := Price(item.Qty)
		if err != nil {
			return nil, 0, fmt.Errorf("%q: %w", item.Name, err)
		}
		if p > math.MaxInt-total {
			return nil, 0, errors.New("widgets: order total overflows int")
		}
		prices[i] = p
		total += p
	}
	return prices, total, nil
}
