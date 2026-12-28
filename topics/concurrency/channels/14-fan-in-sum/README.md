# 14 — Fan-in: merging two channels

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/14-fan-in-sum) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/14-fan-in-sum/main.go)

## Question

```go
func produce(start, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- start + i
		}
	}()
	return out
}

func main() {
	inputs := []<-chan int{produce(0, 3), produce(100, 2)}

	merged := make(chan int)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				merged <- v
			}
		}()
	}
	go func() {
		wg.Wait()
		close(merged)
	}()

	sum, count := 0, 0
	for v := range merged {
		sum += v
		count++
	}
	fmt.Println("count:", count)
	fmt.Println("sum:", sum)
}
```

Predict both lines. The values arrive in a random order, so why is the output always the same?

Run it: `go run ./topics/concurrency/channels/14-fan-in-sum`

<details markdown="1">
<summary>Answer</summary>

```text
count: 5
sum: 204
```

**Explanation**

- Five values arrive in some order: `0, 1, 2` from the first producer and `100, 101` from the second. Their order changes between runs, but the count and the sum do not.
- The `wg.Wait()` goroutine closes `merged` only after all the forwarding goroutines have finished. Without it, `main`'s `range` would never end, or it would end too early.
- This is "fan-in": several channels merged into one. The merged order is not defined, so only order-independent results (like a sum or a count) are predictable.

</details>
