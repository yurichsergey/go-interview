# 05 — A receive from a nil channel blocks forever

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/05-nil-channel-deadlock) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/05-nil-channel-deadlock/main.go)

## Question

```go
func main() {
	var ch chan int
	fmt.Println("before")
	<-ch
	fmt.Println("after")
}
```

Predict the output. `ch` is declared but never made, so it is `nil`. What does a receive from a `nil` channel do, and does `after` ever print? The program's last lines come from the runtime, so predict the first two lines and the message after them.

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/05-nil-channel-deadlock`

<details markdown="1">
<summary>Answer</summary>

```text
before
fatal error: all goroutines are asleep - deadlock!
```

**Explanation**

- A receive from a `nil` channel blocks forever. It never becomes ready, because no value can ever arrive on it.
- `main` is the only goroutine, so nothing else can run. The runtime sees that every goroutine is blocked and stops the program with `all goroutines are asleep - deadlock!`.
- The message is followed by a stack trace of the blocked goroutines, and the exit status is `2`. The trace is omitted from the answer above because its addresses change.
- `after` is never printed. A `nil` channel is a common cause of a silent hang, so always make a channel with `make` before using it.

</details>
