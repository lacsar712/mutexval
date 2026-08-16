package counter

import "sync"

// Counter counts with a mutex.
type Counter struct {
	sync.Mutex
	n int
}

// Inc increments the counter.
func (c *Counter) Inc() {
	c.Lock()
	c.n++
	c.Unlock()
}

// Value returns n.
func (c *Counter) Value() int {
	c.Lock()
	defer c.Unlock()
	return c.n
}
