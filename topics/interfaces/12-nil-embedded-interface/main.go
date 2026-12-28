package main

import "fmt"

type Logger interface {
	Log(msg string)
}

type Service struct {
	Logger
	name string
}

func main() {
	s := Service{name: "api"}
	fmt.Println(s.Logger == nil, s.name)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	s.Log("hello")
	fmt.Println("not reached")
}
