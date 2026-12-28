# 18 — Loop variables and closures

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/18-loop-variable-capture) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/18-loop-variable-capture/main.go)

## Question

```go
nums := []int{1, 2, 3}

var ptrs []*int
for _, v := range nums {
	ptrs = append(ptrs, &v)
}
for _, p := range ptrs {
	fmt.Print(*p, " ")
}
fmt.Println()

var funcs []func() int
for i := 0; i < 3; i++ {
	funcs = append(funcs, func() int { return i * i })
}
for _, f := range funcs {
	fmt.Print(f(), " ")
}
fmt.Println()
```

Predict both lines. What would they print before Go 1.22?

Run it: `go run ./topics/slices/18-loop-variable-capture`

<details markdown="1">
<summary>Answer</summary>

```text
1 2 3 
0 1 4 
```

(The trailing spaces come from `fmt.Print` with a string separator.)

**Explanation**

- Since **Go 1.22**, each loop iteration has its own copy of the loop variable (`v` and `i`). That is why each pointer and each closure keeps its own value.
- This applies only when the module declares `go 1.22` or later. This repo's `go.mod` does.
- Before Go 1.22 both loops shared one variable. The first loop would print `3 3 3` (all pointers point at the final `v`), and the second would print `9 9 9` (each closure sees `i == 3`).
- Still, when you store pointers or closures in a slice, be explicit about what you capture.

</details>
