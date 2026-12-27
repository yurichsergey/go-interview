package main

import "fmt"

func main() {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	fmt.Println(m)

	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	fmt.Println(len(keys))
}
