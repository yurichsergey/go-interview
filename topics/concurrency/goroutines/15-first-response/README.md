# 15 — First response wins

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/15-first-response) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/15-first-response/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/15-first-response/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `FirstResponse(fns ...func() string) string` — start every function in its own goroutine. Return the result of the function that finishes first. With no functions, return `""`.

The other goroutines must not leak. `FirstResponse` returns without waiting for them, but they must still be able to finish and exit, even though nothing reads their results. A goroutine that is blocked forever on a send is a leak.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/15-first-response
```

The tests fail until you implement the function.

## Hints

- A channel is the natural way to pass a result from a goroutine. Read one value from it.
- What is the channel's capacity? If it is unbuffered, a slow goroutine waits forever for a reader that has already left.
- Make the buffer as large as the number of functions.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The first value received on `results` is the first result, because each goroutine sends its result as soon as it has one.
- The buffer has one slot per function. A slow goroutine can always send, even after `FirstResponse` has returned, so it exits instead of leaking. With an unbuffered channel, every slow goroutine would stay blocked on its send forever.
- With no functions, the function returns `""` before any channel is made. Otherwise `<-results` would block forever.

```go
func FirstResponse(fns ...func() string) string {
	if len(fns) == 0 {
		return ""
	}
	results := make(chan string, len(fns))
	for _, fn := range fns {
		go func() {
			results <- fn()
		}()
	}
	return <-results
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/15-first-response`.

</details>
