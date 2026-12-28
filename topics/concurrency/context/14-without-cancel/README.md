# 14 — WithoutCancel keeps values but not cancellation

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/14-without-cancel) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/14-without-cancel/main.go)

## Question

```go
type key string

func main() {
	base := context.WithValue(context.Background(), key("user"), "ann")
	parent, cancel := context.WithCancel(base)
	detached := context.WithoutCancel(parent)

	cancel()

	fmt.Println("parent:", parent.Err())
	fmt.Println("detached:", detached.Err(), detached.Value(key("user")))
	fmt.Println("detached done is nil:", detached.Done() == nil)
}
```

Predict every line the program prints. Which parts of the parent does `detached` keep?

Run it: `go run ./topics/concurrency/context/14-without-cancel`

<details markdown="1">
<summary>Answer</summary>

```text
parent: context canceled
detached: <nil> ann
detached done is nil: true
```

**Explanation**

- `WithoutCancel` (Go 1.21 and later) returns a context with the same values as its parent, but with no cancellation and no deadline.
- So `detached` still has `user == "ann"`, and its `Err` is `nil` even though the parent was cancelled.
- Use it for work that must finish after the request is over, such as writing an audit record. The values (for example a trace ID) are still needed, but the cancel should not stop the work.

</details>
