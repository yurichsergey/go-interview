# 14 — Parse times and durations

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/14-next-deadline) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/14-next-deadline/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/14-next-deadline/stdlib_test.go)

## Task

In `stdlib.go`, implement `NextDeadline(start, d string) (string, error)`:

1. Parse `start` as an RFC 3339 time, for example `2024-03-09T10:00:00Z`, with `time.Parse` and `time.RFC3339`.
2. Parse `d` as a duration, for example `90m` or `1h`, with `time.ParseDuration`.
3. Add the duration to the time, and return the result formatted as RFC 3339.
4. If either input fails to parse, return the error.

For example, `NextDeadline("2024-03-09T10:00:00Z", "90m")` is `"2024-03-09T11:30:00Z"`. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/14-next-deadline
```

The tests fail until you implement the function.

## Hints

- `time.RFC3339` is the layout constant for the format in the examples.
- `t.Add(dur)` adds a duration to a time. It does not change `t`, so keep the result.
- Crossing midnight or the end of February needs no extra code. `Add` handles it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `time.Parse` and `time.Format` use the same layout, so the text round-trips. `RFC3339` is the standard format for timestamps in JSON and HTTP headers.
- `time.ParseDuration` reads strings such as `90m` and `1h30m`, and `Add` moves the time by that amount.
- Each step checks its error before it uses the value, so a bad input returns the error instead of a zero time.

```go
func NextDeadline(start, d string) (string, error) {
	t, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return "", err
	}
	dur, err := time.ParseDuration(d)
	if err != nil {
		return "", err
	}
	return t.Add(dur).Format(time.RFC3339), nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/14-next-deadline`.

</details>
