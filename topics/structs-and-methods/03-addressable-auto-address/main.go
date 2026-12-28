package main

import "fmt"

type Stack struct{ items []int }

func (s *Stack) Push(v int) { s.items = append(s.items, v) }
func (s Stack) Len() int    { return len(s.items) }

func main() {
	var s Stack
	s.Push(1)
	s.Push(2)
	fmt.Println(s.Len())

	ptr := &s
	ptr.Push(3)
	fmt.Println(ptr.Len(), s.Len())

	fmt.Println(Stack{items: []int{9}}.Len())
}
