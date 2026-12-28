# 07 — Reset a stopped timer to a shorter wait

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/07-timer-reset-fires) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/07-timer-reset-fires/main.go)

## Question

```go
func main() {
	t := time.NewTimer(time.Hour)
	t.Stop()

	t.Reset(time.Millisecond)
	<-t.C
	fmt.Println("fired")
}
```

Predict the output. The timer was set to an hour, stopped, and then reset to a millisecond. Does the receive wait an hour?

Run it: `go run ./topics/concurrency/select-and-timers/07-timer-reset-fires`

<details markdown="1">
<summary>Answer</summary>

```text
fired
```

**Explanation**

- `Stop` cancels the hour-long wait before it ran. Nothing was in the channel, so there was nothing to drain.
- `Reset` starts the timer again with the new duration, one millisecond. The next value on `t.C` comes after that.
- The receive returns after about a millisecond, and `fired` is printed.
- `Reset` is safe to call on a timer that has fired and been drained, or one you have stopped. Exercise 14 covers the case where a timer has fired but its value has not been read.

</details>
