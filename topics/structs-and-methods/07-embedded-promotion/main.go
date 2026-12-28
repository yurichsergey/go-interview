package main

import "fmt"

type Animal struct{ Name string }

func (a Animal) Describe() string { return "animal " + a.Name }
func (a Animal) Kind() string     { return "generic" }

type Dog struct {
	Animal
	Breed string
}

func (d Dog) Kind() string { return "dog" }

func main() {
	d := Dog{Animal{Name: "Rex"}, "lab"}
	fmt.Println(d.Name)
	fmt.Println(d.Describe())
	fmt.Println(d.Kind(), d.Animal.Kind())
}
