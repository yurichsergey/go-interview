# 11 — Collect results from goroutines

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/11-collect-results) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/11-collect-results/main.go)

## Question

```go
func main() {
	results := make(chan int, 4)
	var wg sync.WaitGroup

	for _, n := range []int{1, 2, 3, 4} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- n * n
		}()
	}

	wg.Wait()
	close(results)

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println("sum of squares:", sum)
}
```

Predict the output. Does the order in which the goroutines finish change the answer?

Run it: `go run ./topics/concurrency/goroutines/11-collect-results`

<details markdown="1">
<summary>Answer</summary>

```text
sum of squares: 30
```

**Explanation**

- The goroutines finish in any order, but the sum does not depend on the order. Addition is commutative, so the result is always `1 + 4 + 9 + 16 = 30`.
- The channel is buffered with room for all four values, so no goroutine blocks while sending. Without the buffer, a send would wait for `main`, which is still in `wg.Wait()`. That would deadlock.
- `close(results)` must come after `wg.Wait()`. Closing too early would make a late send panic.
- Use a sum like this only when the order does not matter. If the order matters, store each result by index (see `ParallelMap` in exercise 06).

</details>
