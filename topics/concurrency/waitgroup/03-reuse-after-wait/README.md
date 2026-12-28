# 03 — Reusing a WaitGroup

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/03-reuse-after-wait) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/03-reuse-after-wait/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	var total atomic.Int64

	for round := 1; round <= 2; round++ {
		for i := range 3 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				total.Add(int64(round*10 + i))
			}()
		}
		wg.Wait()
		fmt.Println("after round", round, "total", total.Load())
	}
}
```

Predict both lines. Is the same `WaitGroup` allowed to start a second round?

Run it: `go run ./topics/concurrency/waitgroup/03-reuse-after-wait`

<details markdown="1">
<summary>Answer</summary>

```text
after round 1 total 33
after round 2 total 96
```

**Explanation**

- Round 1 adds `10 + 11 + 12 = 33`. Round 2 adds `20 + 21 + 22 = 63`, so the total is `96`.
- A `WaitGroup` can be reused once `Wait` has returned, because the counter is back at zero. Each round starts from zero.
- The rule is that `Add` must not be called while another goroutine is still in `Wait`, unless the counter is zero. Here `Wait` finishes before the next round starts.

</details>
