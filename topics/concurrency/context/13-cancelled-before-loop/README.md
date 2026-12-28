# 13 — A cancelled context wins over default

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/13-cancelled-before-loop) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/13-cancelled-before-loop/main.go)

## Question

```go
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	steps := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("stopped after", steps, "steps:", ctx.Err())
			return
		default:
			steps++
		}
	}
}
```

Predict the output. Why does the loop never do any work?

Run it: `go run ./topics/concurrency/context/13-cancelled-before-loop`

<details markdown="1">
<summary>Answer</summary>

```text
stopped after 0 steps: context canceled
```

**Explanation**

- `default` runs only when no other case is ready. `ctx.Done()` is closed, so it is ready at once, and `select` never reaches `default`.
- The loop checks for cancellation before it does any work, so a cancelled context stops it straight away.
- The same `select` pattern in a loop is the standard way to honour cancellation. Exercise 07 uses it to count values until the context is done.

</details>
