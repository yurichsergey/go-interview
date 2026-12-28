# 08 — Go's reference time for formatting

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/08-time-format-layout) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/08-time-format-layout/main.go)

## Question

```go
func main() {
	t := time.Date(2024, time.March, 9, 14, 5, 0, 0, time.UTC)
	fmt.Println(t.Format("2006-01-02 15:04"))
	fmt.Println(t.Format("Jan 2, 2006 at 3:04pm"))
}
```

Predict the two lines. Go does not use `%Y-%m-%d` for dates. Its layout is a fixed reference time, `Mon Jan 2 15:04:05 MST 2006`, and each part of it stands for a field. Which part is the month, and which is the hour?

Run it: `go run ./topics/stdlib-io-and-http/08-time-format-layout`

<details markdown="1">
<summary>Answer</summary>

```text
2024-03-09 14:05
Mar 9, 2024 at 2:05pm
```

**Explanation**

- The layout is the reference time `Mon Jan 2 15:04:05 MST 2006`. Each part stands for a field: `2006` is the year, `01` is the month as a number, `02` is the day, and `15` is the hour on a 24-hour clock.
- In the second layout, `Jan` is the month name, `2` is the day, `3` is the hour on a 12-hour clock, `2006` is the year, and `pm` is the meridian marker.
- The hour `14` shows as `2` on the 12-hour clock, with `pm` after it. The year `2024` is filled in from the time.
- Any digits in a layout that are not one of these reference parts are literal text. Writing `2024` in a layout prints `2024` whatever the time is, so use the reference parts.

</details>
