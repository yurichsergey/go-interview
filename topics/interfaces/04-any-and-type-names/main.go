package main

import "fmt"

func main() {
	values := []any{42, "go", 3.5, []int{1, 2}, map[string]int{"a": 1}, nil, true}
	for _, v := range values {
		fmt.Printf("%T %v\n", v, v)
	}
}
