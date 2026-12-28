# 09 — A deadline that has already passed

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/09-expired-deadline) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/09-expired-deadline/main.go)

## Question

```go
func main() {
	past := time.Now().Add(-time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), past)
	defer cancel()

	fmt.Println(ctx.Err())
	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded))
	fmt.Println(ctx.Err() == context.Canceled)
}
```

Predict every line the program prints. Which error does a deadline produce, and how is it different from a cancel?

Run it: `go run ./topics/concurrency/context/09-expired-deadline`

<details markdown="1">
<summary>Answer</summary>

```text
context deadline exceeded
true
false
```

**Explanation**

- The deadline is already in the past, so the context is done straight away, before `WithDeadline` returns.
- A deadline ends the context with `context.DeadlineExceeded`, not `context.Canceled`. The two are different values, so the last line is `false`.
- Check for a deadline with `errors.Is(err, context.DeadlineExceeded)`. It is the right way to tell a timeout from a cancel, and it also works when the error has been wrapped.

</details>
