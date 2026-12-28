# 05 — Join Stringers

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/05-stringer-join) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/05-stringer-join/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/05-stringer-join/interfaces_test.go)

## Task

`fmt.Stringer` is the interface with one method, `String() string`. Many standard types implement it, and so can yours. In `interfaces.go`, implement:

- `Join(items []fmt.Stringer, sep string) string` — call `String()` on each item and join the results with `sep`. For no items, return `""`.

Do not change the signature. The test has its own `money` type that implements `fmt.Stringer`.

## Run the tests

```bash
go test ./topics/interfaces/05-stringer-join
```

The tests fail until you implement the function.

## Hints

- `strings.Join` does the joining. You only need a slice of strings first.
- Calling `item.String()` is enough. You do not need `fmt.Sprint` here.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The parameter is `[]fmt.Stringer`, so `Join` works with any type that has a `String` method. The function never needs to know the concrete type.
- The result slice is created with `make` and the length of `items`. The capacity is set up front, so there is only one allocation for the slice.

```go
func Join(items []fmt.Stringer, sep string) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, item.String())
	}
	return strings.Join(parts, sep)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/05-stringer-join`.

</details>
