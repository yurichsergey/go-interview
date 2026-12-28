# 01 — What Stop returns

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/01-timer-stop-result) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/01-timer-stop-result/main.go)

## Question

```go
func main() {
	t := time.NewTimer(time.Hour)
	fmt.Println("stopped:", t.Stop())
	fmt.Println("stopped again:", t.Stop())
}
```

Predict the two lines. `Stop` reports whether it stopped a timer that had not fired yet. What does it return the second time?

Run it: `go run ./topics/concurrency/select-and-timers/01-timer-stop-result`

<details markdown="1">
<summary>Answer</summary>

```text
stopped: true
stopped again: false
```

**Explanation**

- The timer is set for one hour, so it has not fired. `Stop` cancels it and returns `true`.
- The second `Stop` finds nothing to cancel, so it returns `false`.
- The return value tells you whether the timer was still pending. It does not tell you whether the channel has a value.
- When `Stop` returns `false` on a timer that fired, the channel may hold a value. Exercise 14 of this chapter shows how to drain it before a `Reset`.

</details>
