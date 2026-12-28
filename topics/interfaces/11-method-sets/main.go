package main

import "fmt"

type Incrementer interface {
	Inc()
}

type Count struct{ n int }

func (c *Count) Inc()    { c.n++ }
func (c Count) Get() int { return c.n }

func main() {
	var c Count
	c.Inc() // c is addressable, so Go calls (&c).Inc()
	c.Inc()
	fmt.Println(c.Get())

	var i Incrementer = &c
	i.Inc()
	fmt.Println(c.n)

	_, ok := any(c).(Incrementer)
	fmt.Println("Count implements Incrementer:", ok)

	_, ok = any(&c).(Incrementer)
	fmt.Println("*Count implements Incrementer:", ok)
}
