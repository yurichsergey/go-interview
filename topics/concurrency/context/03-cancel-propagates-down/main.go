package main

import (
	"context"
	"fmt"
)

func main() {
	parent, cancel := context.WithCancel(context.Background())
	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()
	grandchild := context.WithValue(child, "k", "v")

	cancel()

	fmt.Println("child:", child.Err())
	fmt.Println("grandchild:", grandchild.Err())
}
