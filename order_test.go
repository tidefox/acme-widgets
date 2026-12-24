package widgets

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestParseOrder(t *testing.T) {
	got, err := ParseOrder("\n bolt 3\r\n\n \t\nnut\t0\n")
	if want := (Order{{"bolt", 3}, {"nut", 0}}); err != nil || !slices.Equal(got, want) {
		t.Errorf("ParseOrder = %v, %v; want %v", got, err, want)
	}
}

func TestParseOrderErrors(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"bolt x", `line 1: bad quantity "x"`},
		{"bolt 1.5", `line 1: bad quantity "1.5"`},
		{"bolt 99999999999999999999", `line 1: bad quantity`},
		{"nut 1\n\nbolt -2", "line 3: negative quantity -2"},
		{"\n5", "line 2: missing name"},
		{"bolt", "line 1: missing quantity"},
		{"blue bolt 5", `line 1: want "<name> <quantity>"`},
		{"bolt 1\nnut 2\nbolt 3", `line 3: name "bolt" used twice`},
	} {
		got, err := ParseOrder(c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) || got != nil {
			t.Errorf("ParseOrder(%q) = %v, %v; want error with %q", c.text, got, err, c.want)
		}
	}
}

func TestTotalDiscountsEachLine(t *testing.T) {
	for _, c := range []struct {
		order Order
		want  int
	}{
		{nil, 0},
		// 198 widgets in all, but no line reaches the discount.
		{Order{{"a", 99}, {"b", 99}}, 59400},
		{Order{{"a", 99}, {"b", 100}}, 56700},
	} {
		got, err := c.order.Total()
		if err != nil || got != c.want {
			t.Errorf("%v.Total() = %d, %v; want %d", c.order, got, err, c.want)
		}
	}
}

func TestTotalErrors(t *testing.T) {
	most := math.MaxInt / UnitPrice
	for name, order := range map[string]Order{
		"one line overflows": {{"a", most + 1}},
		// Without a check, this quantity times UnitPrice wraps around.
		"largest quantity":  {{"a", math.MaxInt}},
		"the sum overflows": {{"a", most}, {"b", most}},
		"negative quantity": {{"a", -1}},
	} {
		if got, err := order.Total(); err == nil {
			t.Errorf("%s: Total() = %d; want an error", name, got)
		}
		if got, err := order.Receipt(); err == nil {
			t.Errorf("%s: Receipt() = %q; want an error", name, got)
		}
	}
}
