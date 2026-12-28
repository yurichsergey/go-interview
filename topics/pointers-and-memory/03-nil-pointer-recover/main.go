package main

import "fmt"

type Node struct {
	Val  int
	Next *Node
}

func sumFirstTwo(n *Node) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	total = n.Val + n.Next.Val
	return total, nil
}

func main() {
	list := &Node{Val: 1, Next: &Node{Val: 2}}
	fmt.Println(sumFirstTwo(list))
	fmt.Println(sumFirstTwo(&Node{Val: 9}))
}
