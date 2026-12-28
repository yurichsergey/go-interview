package main

import "fmt"

type T struct{ n int }

func main() {
	a, b := &T{1}, &T{1}
	var x, y any = a, b
	fmt.Println(x == y, *a == *b)

	var u, v any = T{1}, T{1}
	fmt.Println(u == v)

	m := map[any]string{T{1}: "value", a: "pointer"}
	fmt.Println(m[T{1}], m[a], m[b] == "")
}
