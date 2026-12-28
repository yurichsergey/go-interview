# 01 — A worker pool that sums results

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/01-worker-pool-sum) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/01-worker-pool-sum/main.go)

## Question

```go
func main() {
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results <- j * j
			}
		}()
	}

	go func() {
		for i := 1; i <= 4; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println(sum)
}
```

Predict the output. Three workers share the jobs in an unknown order. Does the order change the total?

Run it: `go run ./topics/concurrency/patterns/01-worker-pool-sum`

<details markdown="1">
<summary>Answer</summary>

```text
30
```

**Explanation**

- The workers take jobs in whatever order they become free, so the results arrive in a random order. The sum does not depend on the order, so the output is always the same.
- The pool closes `results` only after every worker has finished, through `wg.Wait` in its own goroutine. Without that, the `range` over `results` would never end.
- The sum is `1 + 4 + 9 + 16 = 30`.
- Use a pool when work is slow and independent. Check the code for shared state before you rely on an order.

</details>
