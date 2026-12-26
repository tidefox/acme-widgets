package widgets

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

func TestText(t *testing.T) {
	for name, tc := range map[string]struct {
		order Order
		want  string
	}{
		"no order":         {nil, ""},
		"empty order":      {Order{}, ""},
		"one line":         {Order{{"bolt", 2}}, "bolt 2\n"},
		"order kept":       {Order{{"nut", 3}, {"bolt", 2}}, "nut 3\nbolt 2\n"},
		"zero quantity":    {Order{{"bolt", 0}}, "bolt 0\n"},
		"largest quantity": {Order{{"bolt", math.MaxInt}}, "bolt " + strconv.Itoa(math.MaxInt) + "\n"},
		"number as name":   {Order{{"7", 1}}, "7 1\n"},
		"percent in name":  {Order{{"50%d", 1}}, "50%d 1\n"},
	} {
		got, err := tc.order.Text()
		if err != nil || got != tc.want {
			t.Errorf("%s: Text = %q, %v, want %q", name, got, err, tc.want)
			continue
		}
		back, err := ParseOrder(got)
		if err != nil || !slices.Equal(back, tc.order) {
			t.Errorf("%s: ParseOrder(%q) = %v, %v, want %v", name, got, back, err, tc.order)
		}
	}
}

func TestTextRejects(t *testing.T) {
	for name, order := range map[string]Order{
		"empty name":        {{"", 1}},
		"blank name":        {{" \t", 1}},
		"space inside":      {{"hex bolt", 1}},
		"space before":      {{" bolt", 1}},
		"space after":       {{"bolt ", 1}},
		"newline in name":   {{"bolt 1\nnut", 2}},
		"no-break space":    {{"hex\u00a0bolt", 1}},
		"name twice":        {{"bolt", 1}, {"nut", 2}, {"bolt", 3}},
		"negative quantity": {{"bolt", -1}},
		"bad second line":   {{"bolt", 1}, {"nut", -1}},
	} {
		if got, err := order.Text(); err == nil || got != "" {
			t.Errorf("%s: Text = %q, %v, want an error and no text", name, got, err)
		}
	}
}

// FuzzText starts from text, so that it reaches every order ParseOrder can make.
func FuzzText(f *testing.F) {
	for _, seed := range []string{
		"",
		"bolt 2\nnut 3\n",
		"\n  bolt\t+007  \r\n\nnut -0",
		"7 1\n50%d 0",
		"b\xffolt 1",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		order, err := ParseOrder(text)
		if err != nil {
			return
		}
		written, err := order.Text()
		if err != nil {
			t.Fatalf("Text of %v: %v", order, err)
		}
		back, err := ParseOrder(written)
		if err != nil || !slices.Equal(back, order) {
			t.Fatalf("ParseOrder(%q) = %v, %v, want %v", written, back, err, order)
		}
	})
}
