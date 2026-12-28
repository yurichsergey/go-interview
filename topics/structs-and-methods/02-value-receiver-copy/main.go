package main

import "fmt"

type Counter struct{ N int }

func (c Counter) IncValue()    { c.N++ }
func (c *Counter) IncPointer() { c.N++ }

func main() {
	c := Counter{}
	c.IncValue()
	fmt.Println("after value receiver:", c.N)
	c.IncPointer()
	fmt.Println("after pointer receiver:", c.N)
	c.IncPointer()
	c.IncValue()
	fmt.Println("final:", c.N)
}
