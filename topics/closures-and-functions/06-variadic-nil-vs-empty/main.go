package main

import "fmt"

func count(xs ...string) (int, bool) {
	return len(xs), xs == nil
}

func main() {
	fmt.Println(count())
	fmt.Println(count([]string{}...))
	fmt.Println(count("a"))
}
