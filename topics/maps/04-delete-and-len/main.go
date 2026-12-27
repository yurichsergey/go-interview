package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	delete(m, "b")
	delete(m, "zzz")
	m["a"] = 10
	fmt.Println(len(m), m)

	delete(m, "c")
	delete(m, "a")
	fmt.Println(len(m), m)
}
