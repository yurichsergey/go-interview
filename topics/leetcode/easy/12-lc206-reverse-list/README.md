# 12 — Reverse a linked list

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/12-lc206-reverse-list) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/12-lc206-reverse-list/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/12-lc206-reverse-list/leetcode_test.go)

## Task

In `leetcode.go`, the stub defines `ListNode`. Implement `ReverseList(head *ListNode) *ListNode`. It reverses the list by changing the `Next` pointers, and returns the new head. A nil list gives `nil`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/12-lc206-reverse-list
```

The tests fail until you implement the function.

## Hints

- Keep three pointers while you walk the list: the previous node, the current node and the next node.
- Save `cur.Next` before you change it, or the rest of the list is lost.
- When the walk ends, the previous node is the new head.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each node is turned around so that it points to the node before it. The first node ends up pointing to `nil`.
- The next node is saved before the pointer is changed, which is why the walk does not lose the list.
- This is the iterative version. A recursive version is shorter but uses stack space proportional to the length.

```go
func ReverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/12-lc206-reverse-list`.

</details>
