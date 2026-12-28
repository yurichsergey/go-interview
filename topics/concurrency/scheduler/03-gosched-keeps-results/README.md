# 03 — Gosched does not change the result

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/03-gosched-keeps-results) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/03-gosched-keeps-results/main.go)

## Question

```go
func main() {
	runtime.GOMAXPROCS(1)

	var wg sync.WaitGroup
	results := make([]int, 3)
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.Gosched()
			results[i] = i * i
		}()
	}
	wg.Wait()
	fmt.Println(results)
}
```

Predict the output. `runtime.Gosched()` lets other goroutines run. Does that change the order of the results?

Run it: `go run ./topics/concurrency/scheduler/03-gosched-keeps-results`

<details markdown="1">
<summary>Answer</summary>

```text
[0 1 4]
```

**Explanation**

- `runtime.Gosched()` yields the P. The current goroutine goes back to the run queue, and another goroutine can run. It does not wait for anything and does not synchronise anything.
- Each goroutine writes only its own slot, `results[i]`. The final values do not depend on the order in which the goroutines run.
- The WaitGroup makes sure every write is finished before `main` prints.
- Use `Gosched` to let others run during a long loop, not to put work in order. If you need an order, use a channel or a lock.

</details>
