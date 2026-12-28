# 02 — Deferred arguments are evaluated at the defer

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/02-defer-args-evaluated) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/02-defer-args-evaluated/main.go)

## Question

```go
func main() {
	x := 1
	defer fmt.Println("deferred sees", x)
	x = 2
	fmt.Println("main sees", x)
}
```

Predict the two lines. Which value of `x` does the deferred call print?

Run it: `go run ./topics/errors-and-defer/02-defer-args-evaluated`

<details markdown="1">
<summary>Answer</summary>

```text
main sees 2
deferred sees 1
```

**Explanation**

- The arguments of a deferred call are evaluated when the `defer` statement runs, not when the call finally happens.
- At the `defer` line, `x` is `1`. That value is saved, so the call prints `1` even though `x` later becomes `2`.
- To see the latest value, pass a closure instead (see exercise 03).

</details>
