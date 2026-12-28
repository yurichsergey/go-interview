# 03 — Atomic counter operations

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/03-atomic-counter-ops) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/03-atomic-counter-ops/main.go)

## Question

```go
func main() {
	var n atomic.Int64

	fmt.Println(n.Add(5))
	fmt.Println(n.CompareAndSwap(4, 10))
	fmt.Println(n.CompareAndSwap(5, 10))
	fmt.Println(n.Load())
}
```

Predict the output. What does `Add` return? When does `CompareAndSwap` change the value?

Run it: `go run ./topics/concurrency/mutex/03-atomic-counter-ops`

<details markdown="1">
<summary>Answer</summary>

```text
5
false
true
10
```

**Explanation**

- `Add(delta)` adds `delta` and returns the new value, so `Add(5)` returns `5`.
- `CompareAndSwap(old, new)` sets the value to `new` only if the current value is `old`. It returns `true` if it changed the value.
- The first swap fails because the value is `5`, not `4`. The second succeeds, so `Load` returns `10`.
- Each of these operations is indivisible. Two goroutines can call `Add` at the same time, and no increment is lost, without a mutex.

</details>
