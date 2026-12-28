# 04 — Cancelling a child leaves the parent alone

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/04-child-cancel-leaves-parent) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/04-child-cancel-leaves-parent/main.go)

## Question

```go
func main() {
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	child, cancelChild := context.WithCancel(parent)
	cancelChild()

	fmt.Println("child:", child.Err())
	fmt.Println("parent:", parent.Err())
}
```

Predict both lines. Which way does cancellation travel?

Run it: `go run ./topics/concurrency/context/04-child-cancel-leaves-parent`

<details markdown="1">
<summary>Answer</summary>

```text
child: context canceled
parent: <nil>
```

**Explanation**

- Cancellation goes from parent to child, never the other way. A child can end its own work early without affecting the work around it.
- The `defer cancelParent()` is still needed, even though the child was cancelled. Each `WithCancel` registers with its parent, and the parent keeps that registration until it is cancelled.

</details>
