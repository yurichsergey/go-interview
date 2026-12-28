# 12 — Channel direction types

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/12-direction-types) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/12-direction-types/main.go)

## Question

```go
func send(ch chan<- int, v int) {
	ch <- v
}

func recv(ch <-chan int) int {
	return <-ch
}

func main() {
	ch := make(chan int, 1)
	send(ch, 42)
	fmt.Println(recv(ch))

	var ro <-chan int = ch
	var so chan<- int = ch
	fmt.Printf("%T %T %T\n", ch, ro, so)
}
```

Predict both lines. Why does a bidirectional channel convert to the one-way types, and not the other way around?

Run it: `go run ./topics/concurrency/channels/12-direction-types`

<details markdown="1">
<summary>Answer</summary>

```text
42
chan int <-chan int chan<- int
```

**Explanation**

- `chan<- int` can only send, and `<-chan int` can only receive. Their types are different from `chan int`, but a bidirectional channel converts to either one.
- The one-way types are useful in function signatures. `send` cannot receive by mistake, and `recv` cannot close the channel or send on it. The compiler enforces this.
- The conversion is one-way. You cannot turn a `<-chan int` back into a `chan int`.
- Use the narrowest type you need in a parameter. That documents the intent and catches mistakes at compile time.

</details>
