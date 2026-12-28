# 07 — A WaitGroup makes the goroutine's writes visible

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/07-waitgroup-happens-before) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/07-waitgroup-happens-before/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	result := 0

	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 42
	}()

	wg.Wait()
	fmt.Println(result)
}
```

Predict the output. The goroutine writes `result`, and `main` reads it after `wg.Wait`. Is the read guaranteed to see the write?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/07-waitgroup-happens-before`

<details markdown="1">
<summary>Answer</summary>

```text
42
```

**Explanation**

- `wg.Done` happens before `wg.Wait` returns. Everything the goroutine did before `Done`, including the write to `result`, is visible after `Wait`.
- Without the `WaitGroup`, `main` could read `result` before the goroutine ran, and print `0`. The race detector would report the unsynchronised access.
- `defer wg.Done()` is placed first in the goroutine, so `Done` runs after the write on every return path.
- The rule is the same as for channels: a synchronisation event links the writes before it to the reads after it.

</details>
