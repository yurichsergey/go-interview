package main

import "fmt"

func main() {
	var m map[string]int
	fmt.Println(m == nil, len(m), m["x"])

	delete(m, "x")
	fmt.Println("delete on a nil map is a no-op")

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	m["x"] = 1
	fmt.Println("not reached")
}
