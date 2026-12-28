# 03 — A deferred closure reads the variable when it runs

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/03-defer-closure-sees-final) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/03-defer-closure-sees-final/main.go)

## Question

```go
func main() {
	x := 1
	defer func() {
		fmt.Println("closure sees", x)
	}()
	x = 2
	fmt.Println("main sees", x)
}
```

Predict the two lines. This program is almost the same as exercise 02. Why does the answer differ?

Run it: `go run ./topics/errors-and-defer/03-defer-closure-sees-final`

<details markdown="1">
<summary>Answer</summary>

```text
main sees 2
closure sees 2
```

**Explanation**

- Here the `defer` has no arguments. It defers a function literal, and the closure keeps a reference to `x`, not a copy.
- The closure runs at the end of `main`, when `x` is `2`, so it prints `2`.
- Exercise 02 copied `x` into the arguments when the `defer` ran. A closure does not copy, so it sees later changes.

</details>
