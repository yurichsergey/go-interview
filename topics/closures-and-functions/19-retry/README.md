# 19 — Retry a function that can fail

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/19-retry) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/19-retry/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/19-retry/closures_test.go)

## Task

A call to a flaky service may fail once and succeed on the next try. In `closures.go`, implement `Retry(attempts int, f func() error) error`:

- Call `f`. If it returns `nil`, stop and return `nil`.
- If it returns an error, call it again, until `attempts` calls have been made.
- Return the error from the last call if every call failed.
- `attempts` of `0` or less still calls `f` once.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/19-retry
```

The tests fail until you implement the function.

## Hints

- Keep the last error in a variable declared before the loop, so you can return it after the loop ends.
- Stop as soon as `f` returns `nil`. Do not call it again.
- If `attempts` is below `1`, set it to `1` first, so `f` runs at least once.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop returns early on success, so `f` is not called after it has worked.
- The last error is kept in `err`, which is returned if every attempt failed.
- Clamping `attempts` to at least `1` makes the behaviour for `0` or less simple and predictable: one call.
- A real retry usually waits between attempts, and it backs off so the service has time to recover. That needs `time` and is covered in a later topic.

```go
func Retry(attempts int, f func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for range attempts {
		if err = f(); err == nil {
			return nil
		}
	}
	return err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/19-retry`.

</details>
