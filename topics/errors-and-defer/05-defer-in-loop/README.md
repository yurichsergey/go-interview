# 05 — Defers in a loop run when the function returns

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/05-defer-in-loop) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/05-defer-in-loop/main.go)

## Question

```go
func work(name string) {
	for i := range 3 {
		defer fmt.Println(name, i)
	}
	fmt.Println(name, "body done")
}

func main() {
	work("a")
	work("b")
}
```

Predict all eight lines. When does a `defer` inside a loop run: at the end of each iteration, or when `work` returns?

Run it: `go run ./topics/errors-and-defer/05-defer-in-loop`

<details markdown="1">
<summary>Answer</summary>

```text
a body done
a 2
a 1
a 0
b body done
b 2
b 1
b 0
```

**Explanation**

- A `defer` runs when the enclosing function returns, not when the loop iteration ends. Three `defer`s in the loop all wait until `work` returns.
- `work("a")` prints its body line, then returns, and its three deferred calls run in reverse order: `2`, `1`, `0`.
- Only after `work("a")` returns does `main` start `work("b")`, which follows the same pattern.
- A loop that opens many files and defers each `Close` keeps all of them open until the function ends. Put the work in a helper function when that matters.

</details>
