# 14 — Run a function only once

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/14-once-func) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/14-once-func/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/14-once-func/closures_test.go)

## Task

In `closures.go`, implement `Once(f func()) func()`. It returns a function that calls `f` the first time it is called, and does nothing after that.

- The first call runs `f`.
- Later calls do nothing, so `f` runs exactly once.
- Each `Once` wrapper keeps its own record of whether it has run.

This version is not safe for concurrent use. The `sync.Once` type in the standard library is the concurrent version. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/14-once-func
```

The tests fail until you implement the function.

## Hints

- Keep a `bool` that records whether `f` has run. Capture it in the closure.
- Set the flag before you call `f`, or check it first and set it right after. Either way, `f` must run only once.
- Two wrappers around the same `f` each have their own flag.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `done` flag is captured by the returned closure, so it persists between calls. Setting it to `true` before calling `f` means `f` runs once even if it calls the wrapper again.
- Each `Once` call creates a new `done`, so two wrappers around the same `f` each run it once.
- The standard library's `sync.Once` does the same job and is safe to use from several goroutines. A plain `bool` is not, because two goroutines could both see `false`.

```go
func Once(f func()) func() {
	done := false
	return func() {
		if done {
			return
		}
		done = true
		f()
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/14-once-func`.

</details>
