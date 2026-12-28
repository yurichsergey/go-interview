# 04 — sync.Once runs its function once

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/04-once-runs-once) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/04-once-runs-once/main.go)

## Question

```go
func main() {
	var once sync.Once
	var wg sync.WaitGroup
	calls := 0

	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() {
				calls++
				fmt.Println("initialized")
			})
		}()
	}

	wg.Wait()
	fmt.Println("calls:", calls)
}
```

Predict every line the program prints. How many of the five goroutines run the function?

Run it: `go run ./topics/concurrency/waitgroup/04-once-runs-once`

<details markdown="1">
<summary>Answer</summary>

```text
initialized
calls: 1
```

**Explanation**

- `once.Do(f)` runs `f` only the first time it is called. Other calls wait until that first run has finished, and then return without running `f`.
- So `"initialized"` is printed once, and `calls` is `1`. The five goroutines all finish, but only one of them does the work.
- `sync.Once` is the standard way to do lazy setup that must happen exactly once, such as opening a connection. Exercise 07 builds a lazy value with it.

</details>
