# 13 — Goroutines that start goroutines

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/13-nested-goroutines) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/13-nested-goroutines/main.go)

## Question

```go
func main() {
	results := make(chan string, 3)
	var outer sync.WaitGroup

	outer.Add(1)
	go func() {
		defer outer.Done()
		results <- "outer"

		var inner sync.WaitGroup
		inner.Add(1)
		go func() {
			defer inner.Done()
			results <- "inner"
		}()
		inner.Wait()

		results <- "outer again"
	}()

	outer.Wait()
	close(results)
	for r := range results {
		fmt.Println(r)
	}
}
```

Predict every line the program prints. Why is the order always the same?

Run it: `go run ./topics/concurrency/goroutines/13-nested-goroutines`

<details markdown="1">
<summary>Answer</summary>

```text
outer
inner
outer again
```

**Explanation**

- The outer goroutine sends `"outer"` before it starts the inner one.
- `inner.Wait()` blocks the outer goroutine until the inner one has sent `"inner"`. Only then can it send `"outer again"`.
- Each `Wait` creates a happens-before relationship. Each step is ordered by the one before it, so the output is fixed.
- Remove the `inner.Wait()` and the order of `"inner"` and `"outer again"` is no longer fixed.

</details>
