# 02 — Loop variables in goroutines

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/02-loop-variable-per-iteration) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/02-loop-variable-per-iteration/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	results := make([]int, 3)
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = i * 10
		}()
	}
	wg.Wait()
	fmt.Println(results)
}
```

Predict the output. Which value of `i` does each goroutine see?

Run it: `go run ./topics/concurrency/goroutines/02-loop-variable-per-iteration`

<details markdown="1">
<summary>Answer</summary>

```text
[0 10 20]
```

**Explanation**

- Since Go 1.22, each iteration of a `for` loop has its own `i`. Each goroutine sees the `i` of its own iteration.
- Before Go 1.22, all the closures shared one `i`. By the time they ran, `i` was often `3`. The program would then write to `results[3]` and panic with an index out of range.
- The `wg.Wait()` makes sure every goroutine has finished before `results` is printed.

</details>
