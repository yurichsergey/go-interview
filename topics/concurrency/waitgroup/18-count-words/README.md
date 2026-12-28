# 18 — Count words in parallel

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/18-count-words) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/18-count-words/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/18-count-words/waitgroup_test.go)

## Task

In `waitgroup.go`, implement:

- `CountWords(texts []string, workers int) map[string]int` — count how many times each word appears in `texts`. Words are separated by white space (`strings.Fields`), and counting is case-sensitive: `"Go"` and `"go"` are different words. Split the texts among `workers` goroutines (at least 1), and let each one count into its own map. Merge the maps after all the goroutines have finished. For no texts, return an empty, non-nil map.

The important rule: no map may be written by two goroutines at once. Do not share one map between the workers.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/18-count-words
```

The tests fail until you implement the function.

## Hints

- Give each worker its own `map[string]int`, stored in a slice indexed by worker number.
- Split the texts into chunks as in exercise 05 of the goroutines chapter, with `min` for the bounds.
- After `wg.Wait()`, create the total map and add every partial count into it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each worker writes only to `partial[w]`, so no two goroutines share a map. A shared map written by several goroutines would crash with `concurrent map writes`.
- The merge runs after `Wait`, in one goroutine, so it needs no lock.
- Merging by count, not by overwriting, is what makes the totals add up. `total[word] += n` works even for a word that appears in several workers' maps.

```go
func CountWords(texts []string, workers int) map[string]int {
	chunk := (len(texts) + workers - 1) / workers
	partial := make([]map[string]int, workers)

	var wg sync.WaitGroup
	for w := range workers {
		partial[w] = make(map[string]int)
		start := min(w*chunk, len(texts))
		end := min(start+chunk, len(texts))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, text := range texts[start:end] {
				for _, word := range strings.Fields(text) {
					partial[w][word]++
				}
			}
		}()
	}
	wg.Wait()

	total := make(map[string]int)
	for _, counts := range partial {
		for word, n := range counts {
			total[word] += n
		}
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/18-count-words`.

</details>
