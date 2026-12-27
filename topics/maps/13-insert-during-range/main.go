package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2}

	for k := range m {
		if k == "a" {
			m["z"] = 99
		}
	}
	fmt.Println(len(m), m["z"])
}
