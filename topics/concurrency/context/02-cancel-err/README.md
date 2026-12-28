# 02 — What cancel does

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/02-cancel-err) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/02-cancel-err/main.go)

## Question

```go
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	fmt.Println("before:", ctx.Err())

	cancel()
	<-ctx.Done()
	fmt.Println("after:", ctx.Err())

	cancel()
	fmt.Println("cancel again:", ctx.Err())
}
```

Predict every line the program prints. Does a second call to `cancel` do anything?

Run it: `go run ./topics/concurrency/context/02-cancel-err`

<details markdown="1">
<summary>Answer</summary>

```text
before: <nil>
after: context canceled
cancel again: context canceled
```

**Explanation**

- `Err` is `nil` until the context is cancelled. After `cancel`, `Err` returns `context.Canceled`.
- `Done` is closed by `cancel`, so `<-ctx.Done()` returns at once. Use it to wait for cancellation.
- Calling `cancel` again does nothing. It is safe, and `defer cancel()` is the usual way to make sure it runs.

</details>
