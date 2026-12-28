# 06 — Count allocations with testing.AllocsPerRun

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/06-allocs-zero) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/06-allocs-zero/main.go)

## Question

```go
var sink int

func main() {
	n := testing.AllocsPerRun(100, func() {
		sink += 3
	})
	fmt.Println(n)
}
```

Predict the output. `testing.AllocsPerRun` runs a function many times and reports the average number of heap allocations per run. Does `sink += 3` allocate?

Run it: `go run ./topics/testing-and-benchmarks/06-allocs-zero`

<details markdown="1">
<summary>Answer</summary>

```text
0
```

**Explanation**

- `AllocsPerRun` returns a `float64`, the average number of allocations per call. This makes allocation a number a test can check.
- `sink` is a package-level `int`, and adding to it writes into existing memory. No new memory is needed, so there are no allocations.
- A common use is a test such as `if allocs != 0 { t.Error(...) }` for a hot path that must not allocate.
- Remember that the escape analysis of the compiler decides what allocates. Check with `AllocsPerRun` rather than guessing.

</details>
