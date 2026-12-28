# 05 — Stop a producer with a done channel

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/05-done-stops-producer) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/05-done-stops-producer/main.go)

## Question

```go
func main() {
	done := make(chan struct{})
	out := make(chan int)
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case <-done:
				fmt.Println("producer stopped")
				return
			}
		}
	}()

	fmt.Println(<-out)
	fmt.Println(<-out)
	close(done)
	<-stopped
}
```

Predict the three lines. The producer keeps sending forever, until `done` is closed. What happens to its send after `main` stops reading?

Run it: `go run ./topics/concurrency/patterns/05-done-stops-producer`

<details markdown="1">
<summary>Answer</summary>

```text
1
2
producer stopped
```

**Explanation**

- The producer's `select` offers two options: send the next number, or stop when `done` is closed.
- `main` reads two values, `1` and `2`, and then closes `done`. Nobody reads `out` any more, so the send case is not ready, and the `done` case runs.
- The producer prints `producer stopped` and returns. `main` waits on `stopped`, so the message is printed before the program ends.
- Without the `done` case, the producer would block forever on its send, which is a goroutine leak. Every long-running producer needs a way to stop.

</details>
