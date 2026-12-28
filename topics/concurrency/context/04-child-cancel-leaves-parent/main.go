package main

import (
	"context"
	"fmt"
)

func main() {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	child, cancelChild := context.WithCancel(parent)
	cancelChild()

	fmt.Println("child:", child.Err())
	fmt.Println("parent:", parent.Err())
}
