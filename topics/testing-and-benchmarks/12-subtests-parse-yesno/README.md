# 12 — Subtests and named cases

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/12-subtests-parse-yesno) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/12-subtests-parse-yesno/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/12-subtests-parse-yesno/tests_test.go)

## Task

In `tests.go`, implement `ParseYesNo(s string) (bool, error)`:

- `"yes"`, `"y"`, `"true"` and `"1"` give `true`.
- `"no"`, `"n"`, `"false"` and `"0"` give `false`.
- Ignore spaces around the input, and ignore case, so `" YES "` is `true`.
- Anything else returns `false` and `ErrNotYesNo`.

The test file uses `t.Run` to make one subtest per input, so each case appears by name in the output. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/12-subtests-parse-yesno
```

The tests fail until you implement the function. To run a single subtest, use `go test -run 'TestParseYesNo/true/yes' -v`.

## Hints

- `strings.ToLower(strings.TrimSpace(s))` gives a normalised string to compare.
- A `switch` with several values in one `case` covers each group.
- Return `ErrNotYesNo` for anything you do not recognise, so the test can check it with `errors.Is`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Normalising the input once keeps the `switch` short. Trimming and lower-casing happen in one place.
- Each `case` lists every accepted spelling, so adding one is a one-line change.
- The sentinel `ErrNotYesNo` lets callers check the failure with `errors.Is`, the same as in the errors topic.
- Subtests make the output readable. A failure says `TestParseYesNo/true/YES` rather than a bare line number.

```go
func ParseYesNo(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes", "y", "true", "1":
		return true, nil
	case "no", "n", "false", "0":
		return false, nil
	}
	return false, ErrNotYesNo
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/12-subtests-parse-yesno`.

</details>
