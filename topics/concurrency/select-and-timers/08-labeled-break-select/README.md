# 08 — break inside select only leaves the select

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/08-labeled-break-select) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/08-labeled-break-select/main.go)

## Question

```go
func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	close(ch)

	sum := 0
loop:
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				break loop
			}
			sum += v
		}
	}
	fmt.Println(sum)
}
```

Predict the output. The `break` in the `select` would only leave the `select`, so this code uses a label. Why is `ch` closed before the loop? What does `sum` end up as?

Run it: `go run ./topics/concurrency/select-and-timers/08-labeled-break-select`

<details markdown="1">
<summary>Answer</summary>

```text
3
```

**Explanation**

- An unlabelled `break` inside a `select` ends the `select`, not the `for` loop. Without the label, the loop would run forever.
- `break loop` names the outer `for`, so the loop ends.
- The channel is closed after the two sends, so the receive reports `ok == false` once the buffered values are gone. That is the signal to stop.
- `sum` is `1 + 2 = 3`.

</details>
