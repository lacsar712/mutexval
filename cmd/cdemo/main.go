package main

import (
	"fmt"
	"example.com/mutexval/internal/counter"
)

func main() {
	var c counter.Counter
	c.Inc()
	fmt.Println(c.Value())
}
