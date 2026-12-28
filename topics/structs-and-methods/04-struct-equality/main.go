package main

import "fmt"

type Version struct {
	Major, Minor int
	Tag          string
}

type Config struct {
	Name  string
	Ports [2]int
}

func main() {
	a := Version{1, 2, "rc"}
	b := Version{Major: 1, Minor: 2, Tag: "rc"}
	c := Version{1, 2, ""}
	fmt.Println(a == b, a == c)

	x := Config{"api", [2]int{80, 443}}
	y := Config{"api", [2]int{80, 443}}
	y.Ports[1] = 8443
	fmt.Println(x == y, x != y)
	fmt.Println(x.Ports == [2]int{80, 443})
}
