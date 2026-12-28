package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	fmt.Println("before:", ctx.Err())

	cancel()
	<-ctx.Done()
	fmt.Println("after:", ctx.Err())

	cancel()
	fmt.Println("cancel again:", ctx.Err())
}
