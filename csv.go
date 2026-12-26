package widgets

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// csvHeader is the first row of an order written as CSV.
var csvHeader = []string{"name", "quantity"}

// CSV writes the order as ParseCSV reads it: a "name,quantity" header row, then
// one row per line, in order. An order that ParseCSV could not give back (an
// empty name, a name holding "\r\n", a name used twice or a negative quantity)
// is an error.
func (o Order) CSV() (string, error) {
	rows := [][]string{csvHeader}
	seen := map[string]bool{}
	for _, item := range o {
		if item.Name == "" {
			return "", errors.New("widgets: empty name")
		}
		// encoding/csv reads "\r\n" inside a quoted field back as "\n".
		if strings.Contains(item.Name, "\r\n") {
			return "", fmt.Errorf("widgets: %q: CRLF in name", item.Name)
		}
		if seen[item.Name] {
			return "", fmt.Errorf("widgets: %q: name used twice", item.Name)
		}
		if item.Qty < 0 {
			return "", fmt.Errorf("widgets: %q: negative quantity", item.Name)
		}
		seen[item.Name] = true
		rows = append(rows, []string{item.Name, strconv.Itoa(item.Qty)})
	}
	var b strings.Builder
	if err := csv.NewWriter(&b).WriteAll(rows); err != nil {
		return "", fmt.Errorf("widgets: %w", err)
	}
	return b.String(), nil
}

// ParseCSV reads an order from CSV: a "name,quantity" header row, then one row
// per line. A name is kept as written, must not be empty and may appear only
// once. Blank lines are ignored. Errors give the line number where the row
// starts, counting from 1.
func ParseCSV(text string) (Order, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1 // checked below, to report it as the other errors are

	var order Order
	seen := map[string]bool{}
	header := false
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				return nil, fmt.Errorf("widgets: line %d: %w", pe.StartLine, pe.Err)
			}
			return nil, fmt.Errorf("widgets: %w", err)
		}
		line, _ := r.FieldPos(0)
		if !header {
			if !slices.Equal(record, csvHeader) {
				return nil, fmt.Errorf("widgets: line %d: want header %q", line, strings.Join(csvHeader, ","))
			}
			header = true
			continue
		}
		item, err := parseRecord(record)
		if err == nil && seen[item.Name] {
			err = fmt.Errorf("name %q used twice", item.Name)
		}
		if err != nil {
			return nil, fmt.Errorf("widgets: line %d: %w", line, err)
		}
		seen[item.Name] = true
		order = append(order, item)
	}
	if !header {
		return nil, errors.New("widgets: line 1: missing header")
	}
	return order, nil
}

// parseRecord reads one row after the header.
func parseRecord(record []string) (Item, error) {
	if len(record) != len(csvHeader) {
		return Item{}, fmt.Errorf("want %d fields, got %d", len(csvHeader), len(record))
	}
	if record[0] == "" {
		return Item{}, errors.New("missing name")
	}
	// With two fields, parseItem checks the quantity as ParseOrder does.
	return parseItem(record)
}
