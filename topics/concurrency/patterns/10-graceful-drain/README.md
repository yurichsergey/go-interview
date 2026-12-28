# 10 — Drain the queue before shutdown

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/10-graceful-drain) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/10-graceful-drain/main.go)

## Question

```go
func main() {
	jobs := make(chan string, 2)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := range jobs {
			fmt.Println("done", j)
		}
	}()

	jobs <- "a"
	jobs <- "b"
	close(jobs)
	wg.Wait()
	fmt.Println("all workers stopped")
}
```

Predict the three lines. The jobs are closed right after they are sent. Are the queued jobs still processed before the worker stops?

Run it: `go run ./topics/concurrency/patterns/10-graceful-drain`

<details markdown="1">
<summary>Answer</summary>

```text
done a
done b
all workers stopped
```

**Explanation**

- Closing a buffered channel does not throw away the values already in it. The receiver gets them first, and only then sees the channel as closed.
- The worker's `range` processes `a` and `b`, then stops when the channel is empty and closed.
- `wg.Wait` waits for the worker to return, so `all workers stopped` comes last.
- This is a graceful shutdown: stop accepting work by closing the input, and let the workers finish what is queued.

</details>
