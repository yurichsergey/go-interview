# 09 — Many goroutines can wait on one WaitGroup

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/09-many-waiters) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/09-many-waiters/main.go)

## Question

```go
func main() {
	var work sync.WaitGroup
	var waiters sync.WaitGroup
	var released atomic.Int32

	work.Add(1)
	for range 3 {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			work.Wait()
			released.Add(1)
		}()
	}

	work.Done()
	waiters.Wait()
	fmt.Println("released:", released.Load())
}
```

Predict the output. Do the three goroutines have to start before `work.Done()` is called?

Run it: `go run ./topics/concurrency/waitgroup/09-many-waiters`

<details markdown="1">
<summary>Answer</summary>

```text
released: 3
```

**Explanation**

- `Wait` can be called by any number of goroutines at the same time. When the counter reaches zero, all of them are released.
- It does not matter whether a waiter started before or after `work.Done()`. If the counter is already zero when `Wait` is called, it returns at once.
- The second WaitGroup, `waiters`, is what makes `main` wait for the three goroutines to finish. Without it, `main` could print before they have added to `released`.

</details>
