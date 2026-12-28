package main

import "fmt"

func main() {
	var ptrs []*int
	for i := range 3 {
		ptrs = append(ptrs, &i)
	}
	for _, p := range ptrs {
		fmt.Println(*p)
	}

	vals := []int{10, 20}
	var refs []*int
	for _, v := range vals {
		refs = append(refs, &v)
	}
	fmt.Println(*refs[0], *refs[1])
}
