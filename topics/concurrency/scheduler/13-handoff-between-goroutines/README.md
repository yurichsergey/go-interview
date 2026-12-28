# 13 — Handoff between goroutines

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/13-handoff-between-goroutines) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/13-handoff-between-goroutines/main.go)

## Question

```go
func main() {
	ping := make(chan int)
	pong := make(chan int)

	go func() {
		for v := range ping {
			fmt.Println("pong receives", v)
			pong <- v + 1
		}
		close(pong)
	}()

	for _, i := range []int{0, 2} {
		fmt.Println("ping sends", i)
		ping <- i
		fmt.Println("ping gets", <-pong)
	}
	close(ping)

	_, ok := <-pong
	fmt.Println("pong open:", ok)
}
```

Predict every line the program prints, in order. Two goroutines run here, and the runtime is free to switch between them. Can the order of the lines change?

Run it: `go run ./topics/concurrency/scheduler/13-handoff-between-goroutines`

<details markdown="1">
<summary>Answer</summary>

```text
ping sends 0
pong receives 0
ping gets 1
ping sends 2
pong receives 2
ping gets 3
pong open: false
```

**Explanation**

- Each channel operation is a handoff. `main` sends on `ping`, and the goroutine that receives it sends its answer back on `pong`. Neither side can get ahead of the other.
- `main` prints `ping sends 0` before the send, so it always comes before `pong receives 0`. Likewise, `ping gets` is printed only after `pong` has delivered its value.
- The scheduler decides when each goroutine runs, but a goroutine waiting on a channel cannot continue until its partner is ready. So the order is fixed, even with many Ps.
- After the loop, `close(ping)` ends the goroutine's `range`. It then closes `pong`, so the receive gives `ok == false`.

</details>
