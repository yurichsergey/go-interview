# 07 — A slice stored in a global allocates

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/07-allocs-one) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/07-allocs-one/main.go)

## Question

```go
var sink []int

func main() {
	n := testing.AllocsPerRun(100, func() {
		sink = make([]int, 8)
	})
	fmt.Println(n)
}
```

Predict the output. Each run makes a new slice and stores it in the global `sink`. How many allocations does one run make?

Run it: `go run ./topics/testing-and-benchmarks/07-allocs-one`

<details markdown="1">
<summary>Answer</summary>

```text
1
```

**Explanation**

- `make([]int, 8)` needs a new array. Because the array is stored in a global variable, it outlives the function, so it must live on the heap.
- That is one allocation per run, so `AllocsPerRun` reports `1`.
- Compare exercise 06: the same kind of work with no new memory gives `0`. A test can pin down the exact cost of a change.
- Keeping results in a global is a common cause of hidden allocations, so the test catches it early.

</details>
