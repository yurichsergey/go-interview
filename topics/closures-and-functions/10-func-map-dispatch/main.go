package main

import "fmt"

func main() {
	ops := map[string]func(int, int) int{
		"add": func(a, b int) int { return a + b },
		"mul": func(a, b int) int { return a * b },
	}

	for _, name := range []string{"add", "mul", "sub"} {
		op, ok := ops[name]
		if !ok {
			fmt.Println(name, "unknown")
			continue
		}
		fmt.Println(name, op(6, 7))
	}
}
