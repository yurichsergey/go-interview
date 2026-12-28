package main

import (
	"fmt"
	"sync"
)

func main() {
	setup := sync.OnceFunc(func() {
		fmt.Println("setup runs")
		panic("config missing")
	})

	for range 2 {
		func() {
			defer func() {
				fmt.Println("recovered:", recover())
			}()
			setup()
		}()
	}
}
