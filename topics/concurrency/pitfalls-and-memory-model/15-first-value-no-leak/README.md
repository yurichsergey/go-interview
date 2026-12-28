# 15 — Race several functions without leaking goroutines

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/15-first-value-no-leak) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/15-first-value-no-leak/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/15-first-value-no-leak/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `FirstValue(fns ...func() int) int`. It runs all the functions at once and returns the result of the first one to finish:

- Start every function in its own goroutine.
- Return the first result that arrives.
- The other functions keep running. Their results are thrown away, and their goroutines must not hang forever after `FirstValue` returns.
- With no functions, return `0`.

The test checks that the answer is one of the results, and that the fastest function wins. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/15-first-value-no-leak
```

The tests fail until you implement the function.

## Hints

- A channel receives the results. Each goroutine sends its result on it.
- Make the channel buffered, with room for every function. A goroutine whose result is no longer needed can still send and exit.
- Receive once, and return that value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The channel has room for all the results, so a slow function can still send after `FirstValue` has returned. It finishes and exits instead of blocking forever.
- An unbuffered channel would leak every slow goroutine: after the first receive, each remaining send would wait for a reader that never comes.
- This is a common interview point: when you start goroutines whose results you may discard, size the channel so the sends always complete.

```go
func FirstValue(fns ...func() int) int {
	if len(fns) == 0 {
		return 0
	}
	results := make(chan int, len(fns))
	for _, fn := range fns {
		go func() {
			results <- fn()
		}()
	}
	return <-results
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/15-first-value-no-leak`.

</details>
