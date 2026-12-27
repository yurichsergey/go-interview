package main

import "fmt"

func addItem(m map[string]int) {
	m["apple"] = 5
}

func replace(m map[string]int) {
	m = map[string]int{"pear": 1}
	fmt.Println("inside replace:", m)
}

func main() {
	m := map[string]int{}
	addItem(m)
	replace(m)
	fmt.Println(m)

	var nilMap map[string]int
	fmt.Println(nilMap == nil)
}
