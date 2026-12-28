package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	words := []string{"go", "wait", "group"}
	results := make([]string, len(words))

	var wg sync.WaitGroup
	for i, w := range words {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = strings.ToUpper(w) + "!"
		}()
	}

	wg.Wait()
	fmt.Println(results)
}
