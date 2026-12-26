package widgets

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCSV(t *testing.T) {
	most := strconv.Itoa(math.MaxInt)
	for name, tc := range map[string]struct {
		order Order
		want  string // after the header
	}{
		"no order":         {nil, ""},
		"empty order":      {Order{}, ""},
		"order kept":       {Order{{"nut", 3}, {"bolt", 0}}, "nut,3\nbolt,0\n"},
		"largest quantity": {Order{{"bolt", math.MaxInt}}, "bolt," + most + "\n"},
		"comma":            {Order{{"bolt, hex", 1}}, "\"bolt, hex\",1\n"},
		"quotes":           {Order{{`3" "long" bolt`, 1}}, "\"3\"\" \"\"long\"\" bolt\",1\n"},
		"spaces":           {Order{{" hex bolt ", 1}, {" ", 2}}, "\" hex bolt \",1\n\" \",2\n"},
		"newline":          {Order{{"hex\nbolt", 1}}, "\"hex\nbolt\",1\n"},
		"carriage return":  {Order{{"hex\rbolt\r", 1}}, "\"hex\rbolt\r\",1\n"},
		"header as a line": {Order{{"name", 1}}, "name,1\n"},
	} {
		want := "name,quantity\n" + tc.want
		got, err := tc.order.CSV()
		if err != nil || got != want {
			t.Errorf("%s: CSV = %q, %v, want %q", name, got, err, want)
			continue
		}
		back, err := ParseCSV(got)
		if err != nil || !slices.Equal(back, tc.order) {
			t.Errorf("%s: ParseCSV(%q) = %v, %v, want %v", name, got, back, err, tc.order)
		}
	}
}

func TestCSVRejects(t *testing.T) {
	for name, order := range map[string]Order{
		"empty name":        {{"", 1}},
		"CRLF in name":      {{"hex\r\nbolt", 1}},
		"name twice":        {{"bolt", 1}, {"nut", 2}, {"bolt", 3}},
		"negative quantity": {{"bolt", 1}, {"nut", -1}},
	} {
		if got, err := order.CSV(); err == nil || got != "" {
			t.Errorf("%s: CSV = %q, %v, want an error and no text", name, got, err)
		}
	}
}

func TestParseCSVRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		text string
		line int
	}{
		"empty text":             {"", 1},
		"only blank lines":       {"\n\n", 1},
		"no header":              {"bolt,2\n", 1},
		"wrong header":           {"name,qty\nbolt,2\n", 1},
		"header with more":       {"name,quantity,price\n", 1},
		"wrong header later":     {"\nName,Quantity\n", 2},
		"one field":              {"name,quantity\nbolt\n", 2},
		"three fields":           {"name,quantity\nbolt,2,3\n", 2},
		"bad quantity":           {"name,quantity\nnut,1\nbolt,two\n", 3},
		"spaced quantity":        {"name,quantity\nbolt, 2\n", 2},
		"quantity too big":       {"name,quantity\nbolt,99999999999999999999\n", 2},
		"negative quantity":      {"name,quantity\nbolt,-1\n", 2},
		"empty name":             {"name,quantity\n,1\n", 2},
		"name twice":             {"name,quantity\nbolt,1\nnut,2\nbolt,3\n", 4},
		"after a two-line name":  {"name,quantity\n\"a\nb\",1\n\nbolt,x\n", 5},
		"bare quote":             {"name,quantity\nbo\"lt,1\n", 2},
		"quote never closed":     {"name,quantity\nnut,1\n\"bolt,1\nwasher,2\n", 3},
		"bad quote in header":    {"na\"me,quantity\n", 1},
		"two-line row starts at": {"name,quantity\n\"a\nb\",x\n", 2},
	} {
		got, err := ParseCSV(tc.text)
		prefix := "widgets: line " + strconv.Itoa(tc.line) + ": "
		if got != nil || err == nil || !strings.HasPrefix(err.Error(), prefix) {
			t.Errorf("%s: ParseCSV(%q) = %v, %v, want an error starting %q", name, tc.text, got, err, prefix)
		}
	}
}

// FuzzCSV starts from an order, not from text, so that it reaches names that no
// text reads as, which CSV must refuse rather than change.
func FuzzCSV(f *testing.F) {
	f.Add("bolt", 2, "nut", 3)
	f.Add("bolt, hex", 0, `3" bolt`, math.MaxInt)
	f.Add(" spaced ", 1, "\t", 1)
	f.Add("hex\r\nbolt", 1, "hex\rbolt\r", 1)
	f.Add("\n", 1, `\.`, 1)
	f.Add("\ufeffbolt", 1, "b\xffolt", 1)
	f.Add("", 1, "bolt", -1)
	f.Add("bolt", 1, "bolt", 2)
	f.Fuzz(func(t *testing.T, name1 string, qty1 int, name2 string, qty2 int) {
		order := Order{{name1, qty1}, {name2, qty2}}
		bad := name1 == name2
		for _, item := range order {
			bad = bad || item.Name == "" || strings.Contains(item.Name, "\r\n") || item.Qty < 0
		}
		written, err := order.CSV()
		if (err != nil) != bad {
			t.Fatalf("CSV of %#v = %q, %v, want an error: %t", order, written, err, bad)
		}
		if bad {
			return
		}
		back, err := ParseCSV(written)
		if err != nil || !slices.Equal(back, order) {
			t.Fatalf("ParseCSV(%q) = %#v, %v, want %#v", written, back, err, order)
		}
	})
}
