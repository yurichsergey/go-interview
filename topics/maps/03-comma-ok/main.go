package main

import "fmt"

func main() {
	m := map[string]int{"zero": 0}

	v1, ok1 := m["zero"]
	v2, ok2 := m["none"]

	fmt.Println(v1, ok1)
	fmt.Println(v2, ok2)
}
