# 11 — A channel orders memory access

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/11-happens-before-via-channel) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/11-happens-before-via-channel/main.go)

## Question

```go
func main() {
	done := make(chan bool)
	msg := ""

	go func() {
		msg = "hello"
		done <- true
	}()

	<-done
	fmt.Println(msg, len(msg))
}
```

Predict the output. Is it guaranteed that `msg` is already set when `main` reads it?

Run it: `go run ./topics/concurrency/channels/11-happens-before-via-channel`

<details markdown="1">
<summary>Answer</summary>

```text
hello 5
```

**Explanation**

- The goroutine writes `msg` before it sends on `done`. The receive in `main` completes only after that send. So the write to `msg` happens before the read, and the read always sees `"hello"`.
- The Go memory model guarantees this ordering: a send on a channel happens before the matching receive completes.
- Without the channel, the program would have a data race. `main` could read `msg` before the goroutine writes it, and the race detector would report it.

</details>
