package widgets

import "testing"

func TestPrice(t *testing.T) {
	for _, c := range []struct{ qty, want int }{{0, 0}, {1, 300}, {4, 1200}, {99, 29700}, {100, 27000}, {1000000, 270000000}} {
		got, err := Price(c.qty)
		if err != nil || got != c.want {
			t.Errorf("Price(%d) = %d, %v; want %d", c.qty, got, err, c.want)
		}
	}
	if _, err := Price(-1); err == nil {
		t.Error("Price(-1): want an error")
	}
}
