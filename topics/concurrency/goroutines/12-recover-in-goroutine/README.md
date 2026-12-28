# 12 — A panic inside a goroutine

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/12-recover-in-goroutine) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/12-recover-in-goroutine/main.go)

## Question

```go
func safeDivide(a, b int, out chan<- string) {
	defer func() {
		if r := recover(); r != nil {
			out <- fmt.Sprint("recovered: ", r)
		}
	}()
	out <- fmt.Sprint("result: ", a/b)
}

func main() {
	out := make(chan string)

	go safeDivide(10, 2, out)
	fmt.Println(<-out)

	go safeDivide(1, 0, out)
	fmt.Println(<-out)
}
```

Predict every line the program prints. What would happen without the `recover`?

Run it: `go run ./topics/concurrency/goroutines/12-recover-in-goroutine`

<details markdown="1">
<summary>Answer</summary>

```text
result: 5
recovered: runtime error: integer divide by zero
```

**Explanation**

- A panic in a goroutine is not caught by the goroutine that started it. Without a `recover` inside the goroutine, the whole program crashes, even if `main` has its own `recover`.
- The `defer` runs while the goroutine unwinds. `recover()` stops the panic, and the deferred function reports the error.
- `a/b` panics before the send, so only one message is sent for the failing call.
- Put a `recover` at the top of every goroutine that can panic, and turn the panic into an error or a message. The `GoSafe` exercise (18) wraps this pattern.

</details>
