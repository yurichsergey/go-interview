# 01 — Waiting with a zero counter

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/01-wait-zero-counter) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/01-wait-zero-counter/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	wg.Wait() // the counter is 0, so Wait returns at once
	fmt.Println("first")

	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("worker")
	}()
	wg.Wait()
	fmt.Println("done")
}
```

Predict every line the program prints. When does the first `Wait` return?

Run it: `go run ./topics/concurrency/waitgroup/01-wait-zero-counter`

<details markdown="1">
<summary>Answer</summary>

```text
first
worker
done
```

**Explanation**

- A `WaitGroup` counts outstanding work. `Add(1)` adds one to the count, `Done()` subtracts one, and `Wait()` blocks until the count is zero.
- When the count is already zero, `Wait` returns at once. That first call does not block.
- The second `Wait` blocks until the goroutine calls `Done`, so `"worker"` is always printed before `"done"`.

</details>
