# 08 — Read a benchmark result from code

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/08-benchmark-bytes) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/08-benchmark-bytes/main.go)

## Question

```go
func main() {
	r := testing.Benchmark(func(b *testing.B) {
		b.SetBytes(1024)
		for range b.N {
		}
	})
	fmt.Println(r.Bytes, r.N > 0)
}
```

Predict the output. `testing.Benchmark` runs a benchmark function and returns its result. The timing changes from run to run, so the program prints only values that are the same every time. Which two values are fixed?

Run it: `go run ./topics/testing-and-benchmarks/08-benchmark-bytes`

<details markdown="1">
<summary>Answer</summary>

```text
1024 true
```

**Explanation**

- `b.SetBytes(1024)` tells the benchmark how much data one operation handles. The result stores that number in `Bytes`, which is what makes throughput (MB/s) reports possible.
- `r.N` is the number of iterations the runner chose. It is always positive once the benchmark has run, so `r.N > 0` is `true`.
- The timing fields, `r.T` and `r.NsPerOp()`, depend on the machine and change every run, so this program does not print them.
- `testing.Benchmark` is useful for comparing approaches inside a program. For real measurements, use `go test -bench` so the results are consistent.

</details>
