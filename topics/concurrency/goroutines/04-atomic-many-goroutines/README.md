# 04 — Ten thousand goroutines

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/04-atomic-many-goroutines) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/04-atomic-many-goroutines/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	var count atomic.Int64

	for range 10000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count.Add(1)
		}()
	}

	wg.Wait()
	fmt.Println(count.Load())
}
```

Predict the output. Is the number always the same?

Run it: `go run ./topics/concurrency/goroutines/04-atomic-many-goroutines`

<details markdown="1">
<summary>Answer</summary>

```text
10000
```

**Explanation**

- A goroutine is cheap: it starts with a small stack that grows as needed. Starting 10,000 of them is normal in Go.
- `count.Add(1)` is atomic, so the goroutines do not lose updates.
- `wg.Wait()` makes sure all of them finished before the value is read.
- If `count` were a plain `int` with `count++`, the result could be smaller than 10000. That is a data race (see the mutex chapter).

</details>
