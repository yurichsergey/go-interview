# 03 — A variable declared outside the loop is shared

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/03-shared-loop-variable) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/03-shared-loop-variable/main.go)

## Question

```go
func main() {
	var fs []func() int
	i := 0
	for ; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	for _, f := range fs {
		fmt.Println(f())
	}
	fmt.Println("i =", i)
}
```

Predict the four lines. Exercise 02 gave each closure its own variable. Here `i` is declared before the loop. Does the per-iteration rule apply?

Run it: `go run ./topics/closures-and-functions/03-shared-loop-variable`

<details markdown="1">
<summary>Answer</summary>

```text
3
3
3
i = 3
```

**Explanation**

- The per-iteration rule from Go 1.22 applies only to a variable declared in the `for` header. Here `i` is declared before the loop, so there is only one `i`.
- All three closures capture that single `i`. When they run, after the loop, `i` is `3`.
- The fix is to copy the value into a new variable inside the loop, or to pass it as an argument, as exercise 02 does by declaring `i` in the header.

</details>
