# 16 — A defer that logs entry and exit

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/16-enter-exit-log) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/16-enter-exit-log/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/16-enter-exit-log/errors_test.go)

## Task

A common pattern is to log when a function starts and when it ends. `defer` makes the second part automatic, as long as the first part runs right away. In `errors.go`, implement:

`Enter(log *[]string, name string) func()`

- Append `"enter <name>"` to `*log` right away, when `Enter` is called.
- Return a function. When that function is called, it appends `"exit <name>"` to `*log`.

With `defer Enter(&log, "f")()`, the `Enter` call runs when the `defer` statement is reached, and the function it returns runs when `f` returns.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/16-enter-exit-log
```

The tests fail until you implement the function.

## Hints

- Append the enter message before you return.
- The returned closure captures `name` and `log`, so it can append the exit message later.
- Note the two pairs of parentheses in `defer Enter(&log, "f")()`. The first call is `Enter`, and the second is the function it returns, which `defer` runs later.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Enter` runs at the `defer` statement, so the enter entry is written right away. The returned closure is what `defer` saves.
- A closure captures `name` and the pointer `log`, so it can write the exit entry when it runs, long after `Enter` returned.
- This is the same idea as the timing helpers you may have seen. The `defer` does the cleanup, so the code in the middle does not have to remember it, and it still runs when the function returns early or panics.

```go
func Enter(log *[]string, name string) func() {
	*log = append(*log, "enter "+name)
	return func() {
		*log = append(*log, "exit "+name)
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/16-enter-exit-log`.

</details>
