# 03 — A timeout case loses to a ready channel

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/03-after-loses-to-ready) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/03-after-loses-to-ready/main.go)

## Question

```go
func main() {
	slow := time.After(time.Hour)
	fast := make(chan string, 1)
	fast <- "fast"

	select {
	case s := <-fast:
		fmt.Println(s)
	case <-slow:
		fmt.Println("slow")
	}
}
```

Predict the output. `time.After` gives a channel that sends after an hour. The `fast` channel already has a value. Which case does `select` take?

Run it: `go run ./topics/concurrency/select-and-timers/03-after-loses-to-ready`

<details markdown="1">
<summary>Answer</summary>

```text
fast
```

**Explanation**

- A `select` takes a case that is ready. `fast` has a buffered value, so its receive is ready right away.
- The timer channel will not be ready for an hour, so it is not a candidate.
- When more than one case is ready, `select` picks one at random. Here only one is ready, so the result is fixed.
- A timeout case is useful only as a limit on waiting. It does not beat a value that is already there.

</details>
