# 06 — For each item, in chunks

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/06-for-each-chunk) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/06-for-each-chunk/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/06-for-each-chunk/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `ForEachChunk(items []int, f func(int))` — call `f` once for every item. Split `items` into at most `runtime.GOMAXPROCS(0)` chunks, and run each chunk in its own goroutine. Return after every call to `f` has finished. `f` may run on several goroutines at once. If `items` is empty, do nothing.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/06-for-each-chunk
```

The tests fail until you implement the function.

## Hints

- Start with `if len(items) == 0 { return }`. Dividing by a worker count of zero would panic.
- Use `min(runtime.GOMAXPROCS(0), len(items))` as the number of workers, then the chunk size `(len(items) + workers - 1) / workers`, as in the parallel-sum exercise.
- Go 1.22 gives each loop iteration its own `start`, so each goroutine has its own range.
- A `sync.WaitGroup` waits for all the chunks.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The number of goroutines follows the number of Ps, so the program does not start more runnable goroutines than it can run at once.
- Each goroutine works on its own range of `items`, so no two goroutines call `f` on the same item.
- The empty case returns before any division, because the chunk size divides by the worker count.

```go
func ForEachChunk(items []int, f func(int)) {
	if len(items) == 0 {
		return
	}
	workers := min(runtime.GOMAXPROCS(0), len(items))
	chunk := (len(items) + workers - 1) / workers

	var wg sync.WaitGroup
	for start := 0; start < len(items); start += chunk {
		end := min(start+chunk, len(items))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, item := range items[start:end] {
				f(item)
			}
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/06-for-each-chunk`.

</details>
