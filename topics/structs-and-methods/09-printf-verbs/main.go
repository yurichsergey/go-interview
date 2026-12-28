package main

import "fmt"

type Inner struct{ A int }

type Outer struct {
	Name string
	In   Inner
	Ptr  *Inner
}

func main() {
	o := Outer{Name: "x", In: Inner{A: 1}, Ptr: &Inner{A: 2}}
	fmt.Printf("%v\n", o.In)
	fmt.Printf("%+v\n", o.In)
	fmt.Printf("%#v\n", o.In)
	fmt.Printf("%v\n", Outer{Name: "y"}.Ptr == nil)
	fmt.Printf("%+v\n", Outer{Name: "y"})
}
