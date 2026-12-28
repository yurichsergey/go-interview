# Go Standard Library: I/O, JSON, Time and HTTP — Exercises

20 exercises on the standard library in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `stdlib.go`, then run `go test` until it passes. A test file is included, and a reference solution is in `solution.go`.

The implement exercises use `httptest` and `sql.NullString` where they need a server or a database value, so no network access beyond the local machine and no real database are needed.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Scan a reader word by word](01-bufio-scanner-words/README.md) | Predict |
| 02 | [Limit how much a reader gives you](02-io-limit-reader/README.md) | Predict |
| 04 | [JSON numbers decode as float64 into any](04-json-numbers-any/README.md) | Predict |
| 06 | [Unexported fields are never encoded](06-json-unexported-skipped/README.md) | Predict |
| 07 | [time.Duration prints as a duration](07-duration-print/README.md) | Predict |
| 11 | [Count lines with bufio.Scanner](11-count-lines/README.md) | Implement |
| 12 | [Encode and decode JSON with struct tags](12-json-user-tags/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 03 | [JSON tags: omitempty, "-" and unexported fields](03-json-omitempty/README.md) | Predict |
| 05 | [JSON keys match field names without regard to case](05-json-case-insensitive/README.md) | Predict |
| 08 | [Go's reference time for formatting](08-time-format-layout/README.md) | Predict |
| 09 | [AddDate and months that are too short](09-time-add-date-normalize/README.md) | Predict |
| 10 | [A query string can repeat a key](10-url-query-values/README.md) | Predict |
| 13 | [Keep a JSON number exactly](13-exact-json-number/README.md) | Implement |
| 14 | [Parse times and durations](14-next-deadline/README.md) | Implement |
| 15 | [Count the days between two dates](15-days-between/README.md) | Implement |
| 16 | [Read only the first n lines](16-first-n-lines/README.md) | Implement |
| 17 | [Read a query parameter in a handler](17-greet-handler/README.md) | Implement |
| 19 | [Count words with a scanner split function](19-word-count-reader/README.md) | Implement |
| 20 | [Turn a nullable database value into a pointer](20-null-string-pointer/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 18 | [An HTTP client with a timeout and a context](18-fetch-with-timeout/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/stdlib-io-and-http/01-bufio-scanner-words

# one implement exercise (fails until you fill in stdlib.go)
go test ./topics/stdlib-io-and-http/11-count-lines

# check the reference solution for an implement exercise
go test -tags solution ./topics/stdlib-io-and-http/11-count-lines

# all implement exercises against your code
go test ./topics/stdlib-io-and-http/...
```
