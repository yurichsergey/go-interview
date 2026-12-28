# 19 — Keep going and report every error

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/19-parse-all) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/19-parse-all/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/19-parse-all/errors_test.go)

## Task

A batch job should not stop at the first bad item. It should parse everything it can and report all the failures. In `errors.go`, implement `ParseAll(inputs []string) ([]int, error)`:

- Parse each string with `strconv.Atoi`, in order.
- Keep the values that parsed, in order. Skip the bad ones.
- For each bad input, make an error with `fmt.Errorf("item %d: %w", i, err)`, where `i` is the index in `inputs` and `err` is the parse error.
- Return the values and `errors.Join` of all the errors. When every input parses, the error is `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/19-parse-all
```

The tests fail until you implement the function.

## Hints

- Keep two slices, one for the values and one for the errors. A `continue` after an error keeps the loop going.
- `errors.Join` with an empty error list returns `nil`, so no separate check is needed.
- The index in the message comes from `range`, not from the count of values.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A batch function should collect its failures instead of returning on the first one. The caller gets the partial results and the full list of problems.
- `%w` keeps each parse error inside its wrapper, and `errors.Join` keeps every wrapper inside the final error. So `errors.Is` finds `strconv.ErrSyntax` even though the outer value is a joined error.
- The index comes from `range`, so the message points at the position in the input, which is what a user needs to fix the data.

```go
func ParseAll(inputs []string) ([]int, error) {
	var values []int
	var errs []error
	for i, s := range inputs {
		n, err := strconv.Atoi(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", i, err))
			continue
		}
		values = append(values, n)
	}
	return values, errors.Join(errs...)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/19-parse-all`.

</details>
