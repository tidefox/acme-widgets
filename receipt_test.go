package widgets

import "testing"

func TestReceipt(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{
			"sprocket 100\nnut 99\n\nbolt 1\n",
			"sprocket  100  270.00\n" +
				"nut        99  297.00\n" +
				"bolt        1    3.00\n" +
				"Total          570.00\n",
		},
		// A name shorter than "Total", one with a two-byte letter, and no cents.
		{"é 0", "é      0  0.00\nTotal     0.00\n"},
		{"", "Total    0.00\n"},
	} {
		order, err := ParseOrder(c.text)
		if err != nil {
			t.Fatal(err)
		}
		got, err := order.Receipt()
		if err != nil || got != c.want {
			t.Errorf("Receipt of %q = %v\n%s\nwant\n%s", c.text, err, got, c.want)
		}
	}
}

func TestAmount(t *testing.T) {
	for cents, want := range map[int]string{0: "0.00", 5: "0.05", 50: "0.50", 123: "1.23"} {
		if got := amount(cents); got != want {
			t.Errorf("amount(%d) = %q; want %q", cents, got, want)
		}
	}
}
