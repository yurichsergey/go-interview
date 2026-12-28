package main

import "fmt"

type MyErr struct{ msg string }

func (e *MyErr) Error() string { return e.msg }

func find(ok bool) error {
	var p *MyErr
	if ok {
		return nil
	}
	return p
}

func main() {
	err := find(true)
	fmt.Println(err == nil)

	err = find(false)
	fmt.Println(err == nil)
	fmt.Printf("%T\n", err)
}
