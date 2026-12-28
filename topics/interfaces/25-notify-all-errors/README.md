# 25 — Notify everyone and join the errors

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/25-notify-all-errors) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/25-notify-all-errors/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/25-notify-all-errors/interfaces_test.go)

## Task

A notifier is an interface with one method, `Notify(msg string) error`. Each one can fail on its own. In `interfaces.go`, implement:

- `NotifyAll(ns []Notifier, msg string) error` — call `Notify(msg)` on every notifier, in order. If one fails, keep going. At the end, return all the errors with `errors.Join`. If there are no errors, return `nil`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/25-notify-all-errors
```

The tests fail until you implement the function.

## Hints

- Collect the errors in a `[]error`, and skip the `nil` ones.
- `errors.Join(errs...)` returns `nil` when every element is `nil` or when the slice is empty, so you do not need a special case.
- `errors.Is` finds each joined error, so the test can check them separately.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop never stops early. Stopping at the first error would leave later notifiers unsent, which is usually wrong for alerts and notifications.
- `errors.Join` (Go 1.20 and later) combines several errors into one value. `errors.Is` and `errors.As` search inside it.
- `errors.Join` returns `nil` when all its inputs are `nil`, so a successful run returns a `nil` `error`, not a typed nil. This is the same rule as exercise 10.

```go
func NotifyAll(ns []Notifier, msg string) error {
	var errs []error
	for _, n := range ns {
		if err := n.Notify(msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/25-notify-all-errors`.

</details>
