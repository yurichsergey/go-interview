package main

import "fmt"

type Team struct {
	Name    string
	Members []string
}

func main() {
	a := Team{Name: "core", Members: []string{"ann", "bob"}}
	b := a
	b.Name = "web"
	b.Members[0] = "cy"
	b.Members = append(b.Members, "dee")

	fmt.Println(a.Name, a.Members)
	fmt.Println(b.Name, b.Members)
}
