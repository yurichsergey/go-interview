package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}

	for k, v := range m {
		if v%2 == 1 {
			delete(m, k)
		}
	}
	fmt.Println(len(m), m)
}
