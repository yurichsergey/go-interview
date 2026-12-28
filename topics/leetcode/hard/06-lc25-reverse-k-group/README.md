# 06 — Reverse nodes in k-groups

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/06-lc25-reverse-k-group) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/06-lc25-reverse-k-group/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/06-lc25-reverse-k-group/leetcode_test.go)

## Task

In `leetcode.go`, the stub defines `ListNode`. Implement `ReverseKGroup(head *ListNode, k int) *ListNode`. Reverse the nodes `k` at a time, and return the new head.

- `1 → 2 → 3 → 4 → 5` with `k = 2` becomes `2 → 1 → 4 → 3 → 5`.
- With `k = 3`, it becomes `3 → 2 → 1 → 4 → 5`.
- If fewer than `k` nodes are left at the end, leave them as they are.
- Reuse the existing nodes. Do not copy values into new ones.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/06-lc25-reverse-k-group
```

The tests fail until you implement the function.

## Hints

- First check that a full group of `k` nodes exists. If it does not, return the list unchanged.
- Reverse one group the way you reverse a whole list: a `prev` and a `cur` pointer.
- After reversing the group, the old first node is now its last node. Point it at the result of the rest of the list.
- A recursive call on the rest of the list handles the groups after this one.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The group is checked before anything changes, so a short last group is left alone.
- Reversing a group uses the same pointer steps as reversing a whole list. After the loop, `prev` is the new first node of the group, and the old first node (`head`) is the group's new last node.
- `head.Next` is set to the result of reversing the rest, so the groups are joined in order. The recursion is one level per group, so the stack depth is about `n / k`.

```go
func ReverseKGroup(head *ListNode, k int) *ListNode {
	end := head
	for i := 0; i < k; i++ {
		if end == nil {
			return head
		}
		end = end.Next
	}

	var prev *ListNode
	cur := head
	for i := 0; i < k; i++ {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	head.Next = ReverseKGroup(cur, k)
	return prev
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/06-lc25-reverse-k-group`.

</details>
