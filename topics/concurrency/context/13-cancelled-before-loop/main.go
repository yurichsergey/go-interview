package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	steps := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("stopped after", steps, "steps:", ctx.Err())
			return
		default:
			steps++
		}
	}
}
