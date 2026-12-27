package main

import "fmt"

type Player struct {
	Name  string
	Score int
}

func main() {
	players := map[string]Player{"ann": {Name: "Ann", Score: 10}}

	p := players["ann"]
	p.Score += 5
	fmt.Println(players["ann"].Score, p.Score)

	players["ann"] = p
	fmt.Println(players["ann"].Score)
}
