# 07 — A panic runs the defers of every frame it passes

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/07-panic-runs-defers) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/07-panic-runs-defers/main.go)

## Question

```go
func inner() {
	defer fmt.Println("inner defer")
	panic("boom")
}

func outer() {
	defer func() {
		fmt.Println("outer recovered:", recover())
	}()
	defer fmt.Println("outer defer")
	inner()
	fmt.Println("not printed")
}

func main() {
	outer()
	fmt.Println("main continues")
}
```

Predict the four lines. A panic unwinds the stack. Which defers run, and in what order? Does `not printed` appear?

Run it: `go run ./topics/errors-and-defer/07-panic-runs-defers`

<details markdown="1">
<summary>Answer</summary>

```text
inner defer
outer defer
outer recovered: boom
main continues
```

**Explanation**

- `panic("boom")` stops `inner` right there. Its own defers run first, so `inner defer` is printed.
- The panic then moves up to `outer`. The defers of `outer` run in reverse order. `outer defer` was deferred last, so it runs first.
- The recovering closure was deferred first, so it runs last. It calls `recover`, which returns `"boom"` and stops the panic.
- `outer` then returns normally to `main`, so `not printed` is skipped and `main continues` runs.

</details>
