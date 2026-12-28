# 03 — A nil pointer dereference panics

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/03-nil-pointer-recover) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/03-nil-pointer-recover/main.go)

## Question

```go
type Node struct {
	Val  int
	Next *Node
}

func sumFirstTwo(n *Node) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	total = n.Val + n.Next.Val
	return total, nil
}

func main() {
	list := &Node{Val: 1, Next: &Node{Val: 2}}
	fmt.Println(sumFirstTwo(list))
	fmt.Println(sumFirstTwo(&Node{Val: 9}))
}
```

Predict the two lines. The second list has no `Next`, so `n.Next` is `nil`. What does reading `n.Next.Val` do? What is `total` when the function returns after the panic?

Run it: `go run ./topics/pointers-and-memory/03-nil-pointer-recover`

<details markdown="1">
<summary>Answer</summary>

```text
3 <nil>
0 recovered: runtime error: invalid memory address or nil pointer dereference
```

**Explanation**

- Reading a field through a `nil` pointer panics. The first list has a `Next`, so the sum is `3`.
- In the second call, `n.Next` is `nil`, so `n.Next.Val` panics before `total` is assigned.
- The deferred function recovers the panic and sets the named result `err`. `total` was never assigned, so it keeps its zero value, `0`.
- A nil pointer check before the dereference is the fix. Recovering from a nil dereference hides the bug, so do it only at a boundary where the program must keep running.

</details>
