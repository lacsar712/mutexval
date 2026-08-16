package counter_test

import (
	"testing"

	"example.com/mutexval/internal/counter"
)

func TestIncVisible(t *testing.T) {
	var c counter.Counter
	c.Inc()
	if c.Value() != 1 {
		t.Fatalf("got %d want 1", c.Value())
	}
}
