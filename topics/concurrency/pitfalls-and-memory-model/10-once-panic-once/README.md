# 10 — sync.Once does not retry after a panic

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/10-once-panic-once) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/10-once-panic-once/main.go)

## Question

```go
func main() {
	var once sync.Once
	for range 2 {
		func() {
			defer func() {
				fmt.Println("recovered:", recover())
			}()
			once.Do(func() {
				fmt.Println("once ran")
				panic("boom")
			})
		}()
	}
}
```

Predict the three lines. The first `Do` panics inside its function. Does the second `Do` run the function again?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/10-once-panic-once`

<details markdown="1">
<summary>Answer</summary>

```text
once ran
recovered: boom
recovered: <nil>
```

**Explanation**

- The first `Do` runs the function, which prints `once ran` and then panics with `boom`. The deferred function recovers the panic.
- `Once` counts the call as done even though it panicked. So the second `Do` returns at once and does not run the function.
- Nothing panics on the second call, so `recover` returns `nil`, and the line shows `recovered: <nil>`.
- If the setup can fail and must be retried, `sync.Once` is the wrong tool. Use a mutex and a flag that is set only on success.

</details>
