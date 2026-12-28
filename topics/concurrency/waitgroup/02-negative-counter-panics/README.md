# 02 — A negative WaitGroup counter panics

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/02-negative-counter-panics) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/02-negative-counter-panics/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	wg.Done()

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	wg.Done() // the counter would go below zero
	fmt.Println("not reached")
}
```

Predict every line the program prints. What does `Done` do when the counter is already zero?

Run it: `go run ./topics/concurrency/waitgroup/02-negative-counter-panics`

<details markdown="1">
<summary>Answer</summary>

```text
recovered: sync: negative WaitGroup counter
```

**Explanation**

- `Done` is the same as `Add(-1)`. If the counter would drop below zero, the WaitGroup panics with `sync: negative WaitGroup counter`.
- The panic stops `main` before `"not reached"`. The `defer` with `recover` catches it so the message can be printed.
- A common cause is calling `Done` once more than `Add`, or calling `Add` with a negative value. Count the `Add` calls and the `Done` calls to find it.

</details>
