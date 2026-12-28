package main

import "fmt"

func main() {
	jobs := make(chan int)
	results := make(chan int)

	go func() {
		<-jobs // takes one job, then returns without sending a result
	}()

	jobs <- 1
	fmt.Println("job sent")
	fmt.Println("result:", <-results)
}
