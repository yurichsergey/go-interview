# 13 — A two-stage pipeline

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/13-pipeline-order) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/13-pipeline-order/main.go)

## Question

```go
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * 2
		}
	}()
	return out
}

func main() {
	for v := range double(generate(1, 2, 3)) {
		fmt.Println(v)
	}
}
```

Predict every line the program prints. Each stage runs in its own goroutine, so why is the order fixed?

Run it: `go run ./topics/concurrency/channels/13-pipeline-order`

<details markdown="1">
<summary>Answer</summary>

```text
2
4
6
```

**Explanation**

- Each stage reads from its input channel and writes to its output channel. A value goes through `generate` before `double` sees it, and values leave each channel in the order they were sent.
- Stages run at the same time, but a channel keeps the order of its values. So `double` receives `1, 2, 3` in that order and sends `2, 4, 6`.
- Each stage closes its output with `defer close(out)`. That is what makes the `range` in `main` end. If a stage forgot the `close`, the program would hang.

</details>
