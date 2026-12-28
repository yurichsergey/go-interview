package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Value() int { return c.n }

func main() {
	c := Counter{n: 1}
	var v interface{ Value() int } = c // the interface gets a copy of c
	c.n = 99
	fmt.Println(c.Value(), v.Value())

	p := &c
	var pv interface{ Value() int } = p // the interface holds the pointer
	c.n = 7
	fmt.Println(pv.Value())
}
