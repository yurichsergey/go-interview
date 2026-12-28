package main

import "fmt"

type Animal struct{ name string }

func (a Animal) Sound() string    { return a.name + " makes a sound" }
func (a Animal) Describe() string { return "animal " + a.name + ": " + a.Sound() }

type Dog struct{ Animal }

func (Dog) Sound() string { return "Woof" }

type Sounder interface {
	Sound() string
}

func main() {
	d := Dog{Animal{"rex"}}
	fmt.Println(d.Sound())
	fmt.Println(d.Animal.Sound())
	fmt.Println(d.Describe())

	var s Sounder = d
	fmt.Println(s.Sound())

	var a Sounder = d.Animal
	fmt.Println(a.Sound())
}
