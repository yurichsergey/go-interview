# 10 — Done in a defer survives a panic

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/10-done-after-panic) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/10-done-after-panic/main.go)

## Question

```go
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("worker", id, "recovered:", r)
		}
	}()

	if id == 2 {
		panic("bad input")
	}
	fmt.Println("worker", id, "ok")
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go worker(2, &wg)
	wg.Wait()
	fmt.Println("all finished")
}
```

Predict every line the program prints. What would happen if `wg.Done()` were not deferred?

Run it: `go run ./topics/concurrency/waitgroup/10-done-after-panic`

<details markdown="1">
<summary>Answer</summary>

```text
worker 2 recovered: bad input
all finished
```

**Explanation**

- The panic runs the deferred functions in reverse order. The `recover` runs first and prints the message, then `wg.Done()` runs.
- Because `Done` is deferred, it runs even though the function panicked. Without that, `Wait` would block forever and the program would hang.
- The rule is to call `defer wg.Done()` as the first line of the goroutine. That way every path, including a panic, reduces the counter.

</details>
