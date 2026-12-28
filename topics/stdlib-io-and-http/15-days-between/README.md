# 15 — Count the days between two dates

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/15-days-between) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/15-days-between/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/15-days-between/stdlib_test.go)

## Task

In `stdlib.go`, implement `DaysBetween(a, b time.Time) int`. It counts calendar days from `a` to `b`:

- Use the UTC date of each time. Ignore the time of day, so 10:00 and 08:00 on the same date are `0` days apart.
- `1 March` to `10 March` is `9` days.
- If `b` is earlier than `a`, the result is negative.
- The leap year counts: `28 February` to `1 March 2024` is `2` days.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/15-days-between
```

The tests fail until you implement the function.

## Hints

- `Sub` gives the exact distance as a `time.Duration`, which includes the hours. Remove the time of day first.
- Build a midnight UTC time for each date with `time.Date(y, m, d, 0, 0, 0, 0, time.UTC)`.
- Divide the difference by `24 * time.Hour`. The result is a `time.Duration`, so convert it to `int`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Converting to UTC first makes the result the same wherever the program runs. Otherwise a date near midnight could land on a different day.
- Rebuilding each date at midnight removes the time of day, so the difference is a whole number of days.
- `time.Date` handles the leap year and the month lengths. No manual calendar arithmetic is needed.

```go
func DaysBetween(a, b time.Time) int {
	a, b = a.UTC(), b.UTC()
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(db.Sub(da) / (24 * time.Hour))
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/15-days-between`.

</details>
