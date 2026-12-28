# 03 — Cancellation flows down the tree

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/03-cancel-propagates-down) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/03-cancel-propagates-down/main.go)

## Question

```go
func main() {
	parent, cancel := context.WithCancel(context.Background())
	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()
	grandchild := context.WithValue(child, "k", "v")

	cancel()

	fmt.Println("child:", child.Err())
	fmt.Println("grandchild:", grandchild.Err())
}
```

Predict both lines. Does the grandchild need a `Done` wait to see the cancellation?

Run it: `go run ./topics/concurrency/context/03-cancel-propagates-down`

<details markdown="1">
<summary>Answer</summary>

```text
child: context canceled
grandchild: context canceled
```

**Explanation**

- Cancelling a context cancels every context derived from it: children, grandchildren and so on. `WithValue` does not cancel anything itself, but it passes the parent's cancellation through.
- The cancellation reaches the children before `cancel` returns, so the program does not need to wait on `Done` to see it.
- This is why one `cancel` at the top of a request stops all the work started under it.

</details>
