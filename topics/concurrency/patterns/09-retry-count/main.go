package main

import "fmt"

func flaky(attempt int) error {
	if attempt < 3 {
		return fmt.Errorf("attempt %d failed", attempt)
	}
	return nil
}

func main() {
	for attempt := 1; ; attempt++ {
		err := flaky(attempt)
		if err == nil {
			fmt.Println("ok after", attempt)
			return
		}
		fmt.Println(err)
	}
}
