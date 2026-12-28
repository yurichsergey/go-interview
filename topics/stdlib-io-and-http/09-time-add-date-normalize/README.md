# 09 — AddDate and months that are too short

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/09-time-add-date-normalize) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/09-time-add-date-normalize/main.go)

## Question

```go
func main() {
	t := time.Date(2024, time.January, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(t.AddDate(0, 1, 0).Format("2006-01-02"))
	fmt.Println(t.AddDate(0, 0, 30).Format("2006-01-02"))
}
```

Predict the two dates. Adding one month to 31 January gives 31 February, and that day does not exist in 2024. What does `AddDate` do with it? How many days after 31 January is 30 days later?

Run it: `go run ./topics/stdlib-io-and-http/09-time-add-date-normalize`

<details markdown="1">
<summary>Answer</summary>

```text
2024-03-02
2024-03-01
```

**Explanation**

- `AddDate(0, 1, 0)` sets the month to February and the day to 31. February 2024 has 29 days, so the date rolls over: 31 February is 2 March.
- `AddDate(0, 0, 30)` adds 30 days. From 31 January, 29 days later is 29 February, and 30 days later is 1 March.
- Both results are normalised by the same rule. `time.Date` does this too, so `time.Date(2024, 2, 31, ...)` also gives 2 March.
- Month arithmetic can surprise you. If a job must run on the last day of each month, compute that date explicitly instead of adding a month.

</details>
