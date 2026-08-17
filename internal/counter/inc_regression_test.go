package counter

import "testing"

// TestIncChangesState is a regression test for the value-receiver bug:
// Inc must mutate the receiver it was called on, not a copy.
func TestIncChangesState(t *testing.T) {
	var c Counter
	for i := 1; i <= 5; i++ {
		c.Inc()
		if got := c.Value(); got != i {
			t.Fatalf("after %d Inc calls: got %d want %d", i, got, i)
		}
	}
}

// TestIncAddressable ensures a pointer-receiver Inc compiles and works
// when invoked on an addressable local, matching the value-receiver API.
func TestIncAddressable(t *testing.T) {
	c := Counter{}
	c.Inc()
	if got, want := c.Value(), 1; got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}
