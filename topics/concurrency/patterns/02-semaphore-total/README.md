# 02 — A channel as a semaphore

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/02-semaphore-total) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/02-semaphore-total/main.go)

## Question

```go
func main() {
	sem := make(chan struct{}, 2)
	var mu sync.Mutex
	total := 0

	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			mu.Lock()
			total += n
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println(total, len(sem))
}
```

Predict the two values. The channel `sem` has room for two values, so at most two goroutines are inside the section at once. What is `len(sem)` after all of them finish?

Run it: `go run ./topics/concurrency/patterns/02-semaphore-total`

<details markdown="1">
<summary>Answer</summary>

```text
15 0
```

**Explanation**

- Each goroutine sends to `sem` before it works, and receives from it when it finishes. The buffer size, 2, is the limit on how many run at once.
- The goroutines add `1` to `5`, so `total` is `15` whatever the order. The mutex protects it from concurrent writes.
- When every goroutine has released its slot, `sem` is empty, so `len(sem)` is `0`.
- A buffered channel is a simple semaphore. The send acquires a slot, and the receive releases it.

</details>
