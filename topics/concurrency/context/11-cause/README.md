# 11 — Why a context was cancelled

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/11-cause) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/11-cause/main.go)

## Question

```go
func main() {
	ctx, cancel := context.WithCancelCause(context.Background())

	cancel(errors.New("shutdown requested"))
	fmt.Println("err:", ctx.Err())
	fmt.Println("cause:", context.Cause(ctx))

	cancel(errors.New("second reason"))
	fmt.Println("cause after second cancel:", context.Cause(ctx))
}
```

Predict every line the program prints. Which reason is kept when `cancel` is called twice?

Run it: `go run ./topics/concurrency/context/11-cause`

<details markdown="1">
<summary>Answer</summary>

```text
err: context canceled
cause: shutdown requested
cause after second cancel: shutdown requested
```

**Explanation**

- `Err` always returns the generic `context.Canceled`. `context.Cause` returns the error that was passed to the cancel function, which explains why the context stopped.
- Only the first cancel sets the cause. The second call is ignored, so the cause stays `shutdown requested`, just as the first cancel is the one that takes effect.
- Use `WithCancelCause` when the code that receives the cancellation needs to know why it happened, for example to log a shutdown reason.

</details>
