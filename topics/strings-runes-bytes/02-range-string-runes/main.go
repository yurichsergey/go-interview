package main

import "fmt"

func main() {
	for i, r := range "aé日" {
		fmt.Printf("%d %c %d\n", i, r, r)
	}
}
