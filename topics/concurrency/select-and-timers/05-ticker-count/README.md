# 05 — A ticker sends on a schedule

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/05-ticker-count) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/05-ticker-count/main.go)

## Question

```go
func main() {
	t := time.NewTicker(time.Millisecond)
	defer t.Stop()

	n := 0
	for range t.C {
		n++
		if n == 3 {
			break
		}
	}
	fmt.Println("ticks:", n)
}
```

Predict the output. A ticker sends the time on `t.C` at a steady interval. How many values does the loop read before it stops?

Run it: `go run ./topics/concurrency/select-and-timers/05-ticker-count`

<details markdown="1">
<summary>Answer</summary>

```text
ticks: 3
```

**Explanation**

- `NewTicker` sends a value every millisecond. Ranging over `t.C` reads one value per tick.
- The loop breaks after the third value, so the count is `3`. The timing changes how long that takes, not the count.
- `defer t.Stop()` stops the ticker when `main` returns. Without it, the ticker keeps running and holds resources.
- A ticker drops ticks when the reader is slow. It does not queue them up without limit.

</details>
