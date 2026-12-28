# 11 — Results by index, after Wait

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/11-results-by-index) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/11-results-by-index/main.go)

## Question

```go
func main() {
	words := []string{"go", "wait", "group"}
	results := make([]string, len(words))

	var wg sync.WaitGroup
	for i, w := range words {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = strings.ToUpper(w) + "!"
		}()
	}

	wg.Wait()
	fmt.Println(results)
}
```

Predict the output. Why is it safe to read `results` in `main` after `Wait`?

Run it: `go run ./topics/concurrency/waitgroup/11-results-by-index`

<details markdown="1">
<summary>Answer</summary>

```text
[GO! WAIT! GROUP!]
```

**Explanation**

- Each goroutine writes its own index, so the writes do not overlap and no lock is needed.
- The order of the output matches `words`, not the order in which the goroutines finished.
- `Wait` happens after every `Done`, and each `Done` happens after the write it guards. So `main` sees all the writes after `Wait` returns. Reading `results` before `Wait` would be a data race.

</details>
