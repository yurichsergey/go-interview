# 03 — A two-stage pipeline

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/03-pipeline-double) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/03-pipeline-double/main.go)

## Question

```go
func gen(nums ...int) <-chan int {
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
	for v := range double(gen(1, 2, 3)) {
		fmt.Println(v)
	}
}
```

Predict the three lines. `gen` produces values, and `double` reads them and produces new ones. Which stage closes its output, and why does `main` stop?

Run it: `go run ./topics/concurrency/patterns/03-pipeline-double`

<details markdown="1">
<summary>Answer</summary>

```text
2
4
6
```

**Explanation**

- Each stage is a goroutine that reads from its input and writes to its output. The stages are joined by channels.
- `gen` closes its output after the last value, so `double`'s `range` ends. `double` then closes its own output, which ends `main`'s `range`.
- The values pass through in order, because there is only one path. Parallel stages would change the order, which is why fan-out needs a merge step to restore it.
- The pattern works because the closer is always the sender. A stage that closes its output tells everything downstream that the data is over.

</details>
