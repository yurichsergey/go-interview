# 12 — atomic.Value keeps one type

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/12-atomic-value-type-mismatch) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/12-atomic-value-type-mismatch/main.go)

## Question

```go
func main() {
	var v atomic.Value
	v.Store("config-1")

	defer func() { fmt.Println("recovered:", recover()) }()

	v.Store(42)
	fmt.Println("stored")
}
```

Predict the output. The first value is a `string`. What happens when a different type is stored?

Run it: `go run ./topics/concurrency/mutex/12-atomic-value-type-mismatch`

<details markdown="1">
<summary>Answer</summary>

```text
recovered: sync/atomic: store of inconsistently typed value into Value
```

**Explanation**

- An `atomic.Value` is for one type only. Its first `Store` fixes that type, and later stores must use the same concrete type.
- Storing an `int` after a `string` panics with `sync/atomic: store of inconsistently typed value into Value`. So `stored` is never printed.
- The deferred `recover` catches the panic and prints the message.
- Typed atomics avoid this problem: `atomic.Pointer[T]` and `atomic.Int64` check the type at compile time. Prefer them in new code, and keep `atomic.Value` for old code.
- `Store(nil)` also panics, so a value cannot be "unset" with it.

</details>
