package main

import "fmt"

func Describe[T any](v T) string {
	switch any(v).(type) {
	case int:
		return "int"
	case string:
		return "string"
	default:
		return "other"
	}
}

func main() {
	fmt.Println(Describe(3), Describe("x"), Describe(2.5))

	var e error
	fmt.Println(Describe(e))
}
