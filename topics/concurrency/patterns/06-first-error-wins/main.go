package main

import (
	"errors"
	"fmt"
	"sync"
)

func main() {
	tasks := []func() error{
		func() error { return nil },
		func() error { return errors.New("task 2 failed") },
		func() error { return nil },
	}

	var once sync.Once
	var firstErr error

	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := t(); err != nil {
				once.Do(func() { firstErr = err })
			}
		}()
	}
	wg.Wait()
	fmt.Println(firstErr)
}
