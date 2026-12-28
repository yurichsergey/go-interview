# 14 — Write a benchmark next to the test

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/14-benchmark-join) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/14-benchmark-join/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/14-benchmark-join/tests_test.go)

## Task

In `tests.go`, implement `JoinComma(parts []string) string`. It joins the parts with `", "` between them. With no parts, return `""`.

The test file has a table test and a benchmark. Benchmarks start with `Benchmark` and take a `*testing.B`. A plain `go test` skips them, so run this one to see how fast your version is:

```bash
go test -bench JoinComma -benchmem ./topics/testing-and-benchmarks/14-benchmark-join
```

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/14-benchmark-join
```

The tests fail until you implement the function.

## Hints

- A loop with `strings.Builder` is one way. Write `", "` before every part except the first.
- `strings.Join(parts, ", ")` does the same thing, which is a useful check on your own code.
- Compare the `-benchmem` output with a version that uses `s += ", " + p` in a loop. The builder allocates far less.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The separator goes before each part except the first, so there is no trailing comma.
- The builder writes into one growing buffer. Concatenating with `+=` in a loop copies the string each time, so the cost grows much faster with the number of parts.
- The benchmark uses `b.ReportAllocs` and calls the function in a loop, which is what a benchmark must do. Setup happens before the loop, so it is not timed.

```go
func JoinComma(parts []string) string {
	var sb strings.Builder
	for i, p := range parts {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p)
	}
	return sb.String()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/14-benchmark-join`.

</details>
