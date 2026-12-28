# 01 — A channel send happens before the receive completes

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/01-happens-before-channel) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/01-happens-before-channel/main.go)

## Question

```go
func main() {
	var msg string
	done := make(chan bool)

	go func() {
		msg = "hello"
		done <- true
	}()

	<-done
	fmt.Println(msg)
}
```

Predict the output. The goroutine writes `msg` and then sends on `done`. Does `main` read the write to `msg`, or could it see an old value?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/01-happens-before-channel`

<details markdown="1">
<summary>Answer</summary>

```text
hello
```

**Explanation**

- The Go memory model says a send on a channel happens before the matching receive completes. So the write `msg = "hello"`, which comes before the send, is visible after the receive.
- Without the channel, there would be no such guarantee. The write could stay in a cache or be reordered, and `main` could read an empty string. The race detector would report it.
- The rule is what lets you pass data between goroutines with channels and no mutex.
- Writing the code this way is safe, but it works only because of the ordering. Remove the send, and the program has a data race.

</details>
