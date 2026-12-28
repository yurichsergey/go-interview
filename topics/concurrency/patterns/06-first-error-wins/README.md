# 06 — Keep the first error from several goroutines

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/06-first-error-wins) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/06-first-error-wins/main.go)

## Question

```go
func main() {
	tasks := []func() error{
		func() error { return nil },
		func() error { return errors.New("task 2 failed") },
		func() error { return nil },
	}

	var once sync.Once
	var firstErr error

	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := t(); err != nil {
				once.Do(func() { firstErr = err })
			}
		}()
	}
	wg.Wait()
	fmt.Println(firstErr)
}
```

Predict the output. Three tasks run at once, and only one fails. Why is `firstErr` safe to read after `wg.Wait`?

Run it: `go run ./topics/concurrency/patterns/06-first-error-wins`

<details markdown="1">
<summary>Answer</summary>

```text
task 2 failed
```

**Explanation**

- Only the second task returns an error, so that is the only value `once.Do` stores.
- `sync.Once` makes sure the assignment runs once, even if several tasks fail. The first failure to reach `Do` wins.
- `wg.Wait` makes every write happen before the read in `main`, so there is no data race on `firstErr`.
- This is a simplified `errgroup`. The real `errgroup` package also cancels the other tasks when one fails.

</details>
