package main

import "fmt"

type User struct {
	Name string
}

func main() {
	nums := []int{1, 2, 3}
	for _, v := range nums {
		v *= 10
		_ = v
	}
	fmt.Println(nums)

	for i := range nums {
		nums[i] *= 10
	}
	fmt.Println(nums)

	users := []User{
		{Name: "Ann"},
		{Name: "Bob"},
	}
	for _, u := range users {
		u.Name = "changed"
	}
	fmt.Println(users)
}
