package main

import "fmt"

func modify(s []int) {
	s[0] = 100
	s = append(s, 200)
	s[1] = 300
	fmt.Println("inside:", s)
}

func main() {
	nums := make([]int, 2)
	nums[0], nums[1] = 1, 2

	modify(nums)
	fmt.Println("outside:", nums)
}
