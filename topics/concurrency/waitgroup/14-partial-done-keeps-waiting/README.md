# 14 — Waiting until the counter reaches zero

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/14-partial-done-keeps-waiting) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/14-partial-done-keeps-waiting/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	wg.Add(3)

	released := make(chan string, 1)
	go func() {
		wg.Wait()
		released <- "released"
	}()

	wg.Done()
	wg.Done()
	select {
	case msg := <-released:
		fmt.Println(msg)
	default:
		fmt.Println("still waiting")
	}

	wg.Done()
	fmt.Println(<-released)
}
```

Predict every line the program prints. How many `Done` calls does it take to release the waiter?

Run it: `go run ./topics/concurrency/waitgroup/14-partial-done-keeps-waiting`

<details markdown="1">
<summary>Answer</summary>

```text
still waiting
released
```

**Explanation**

- `Add(3)` sets the counter to 3. Two `Done` calls leave it at 1, so `Wait` has to keep blocking.
- The `select` with `default` does not block, so it reports `"still waiting"` at once. The waiter has not been released.
- The third `Done` brings the counter to zero, and the waiter sends `"released"`. The receive in `main` then gets it.
- The channel has a buffer of one, so the waiter can send even before `main` reads.

</details>
