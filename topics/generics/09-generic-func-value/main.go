package main

import "fmt"

func Identity[T any](v T) T {
	return v
}

func Apply[T any](f func(T) T, v T) T {
	return f(v)
}

func main() {
	f := Identity[string]
	fmt.Println(f("hi"))

	fmt.Println(Apply(Identity[int], 42))
	fmt.Printf("%T\n", f)
}
