# 08 — range reads a closed channel to the end

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/08-range-drains-closed) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/08-range-drains-closed/main.go)

## Question

```go
func main() {
	ch := make(chan string, 3)
	ch <- "a"
	ch <- "b"
	ch <- "c"
	close(ch)

	for s := range ch {
		fmt.Println(s)
	}
	fmt.Println("done")
}
```

Predict the four lines. The channel is closed before the loop runs. Does the loop see the three values, and does it stop?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/08-range-drains-closed`

<details markdown="1">
<summary>Answer</summary>

```text
a
b
c
done
```

**Explanation**

- A closed channel still gives its buffered values, in order, before it reports that it is empty.
- `range` reads until the channel is closed and empty, then the loop ends. It does not wait for more values.
- Forgetting to close a channel is a common mistake, because the loop then waits forever. Closing it is what tells the reader that no more data is coming.
- This is why `range` is the usual way to read a channel. The `close` is the other half of the contract.

</details>
