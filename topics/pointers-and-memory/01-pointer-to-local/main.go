package main

import "fmt"

func newCounter(start int) *int {
	n := start
	return &n
}

func main() {
	p := newCounter(5)
	*p++

	q := newCounter(5)
	fmt.Println(*p, *q, p == q)
}
