package main

import "fmt"

type Animal interface {
	Sound() string
}

type Dog struct{ name string }

func (d Dog) Sound() string { return d.name + " says woof" }

type Cat struct{}

func (Cat) Sound() string { return "meow" }

func main() {
	animals := []Animal{Dog{"Rex"}, Cat{}}
	for _, a := range animals {
		fmt.Println(a.Sound())
	}

	var a Animal = Cat{}
	fmt.Printf("%T %v\n", a, a)

	_, isDog := a.(Dog)
	fmt.Println(isDog)
}
