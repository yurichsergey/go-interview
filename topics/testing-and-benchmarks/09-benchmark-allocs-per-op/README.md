# 09 — Allocations per operation in a benchmark

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/09-benchmark-allocs-per-op) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/09-benchmark-allocs-per-op/main.go)

## Question

```go
var sink []int

func main() {
	r := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			sink = make([]int, 8)
		}
	})
	fmt.Println(r.AllocsPerOp())
}
```

Predict the output. This is the same allocation as exercise 07, measured by a benchmark instead of `AllocsPerRun`. `AllocsPerOp` divides the total allocations by the number of iterations. What is that number?

Run it: `go run ./topics/testing-and-benchmarks/09-benchmark-allocs-per-op`

<details markdown="1">
<summary>Answer</summary>

```text
1
```

**Explanation**

- The loop runs `b.N` times, and each iteration makes one array for `sink`. The total is `b.N` allocations.
- `AllocsPerOp` is the total divided by `b.N`, so the result is `1`.
- Benchmarks report allocations next to time. With `go test -bench . -benchmem` you see the same figure for every benchmark, so a change that adds an allocation shows up at once.
- Reducing allocations in a hot loop, such as reusing a buffer or a `sync.Pool`, is often the biggest speed-up in Go code.

</details>
