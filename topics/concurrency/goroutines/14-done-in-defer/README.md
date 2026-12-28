# 14 — When wg.Done runs

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/14-done-in-defer) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/14-done-in-defer/main.go)

## Question

```go
func task(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("deferred 1")
	defer fmt.Println("deferred 2")
	fmt.Println("working")
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go task(&wg)
	wg.Wait()

	fmt.Println("all done")
}
```

Predict every line the program prints. Why does `"all done"` come after the deferred messages?

Run it: `go run ./topics/concurrency/goroutines/14-done-in-defer`

<details markdown="1">
<summary>Answer</summary>

```text
working
deferred 2
deferred 1
all done
```

**Explanation**

- Deferred calls run in reverse order (last in, first out). `wg.Done()` was deferred first, so it runs last.
- `wg.Wait()` returns only after `Done` is called. So `main` cannot print `"all done"` until the other deferred messages have printed.
- This is why `defer wg.Done()` should be the first line of the goroutine. Then `Done` runs after the goroutine's other cleanup, even if the function returns early or panics.

</details>
