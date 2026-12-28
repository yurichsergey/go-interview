# 13 — Detect a loop with two pointers

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/13-has-cycle) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/13-has-cycle/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/13-has-cycle/memory_test.go)

## Task

A linked list can loop back on itself, and then walking it never ends. In `memory.go`, implement `HasCycle(head *Node) bool`. It returns `true` when following `Next` from `head` reaches a node that was already visited.

- A nil list has no cycle.
- A node that points to itself is a cycle.
- Use constant extra memory. Do not store the visited nodes in a map.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/13-has-cycle
```

The tests fail until you implement the function.

## Hints

- Use two pointers. `slow` moves one step at a time, and `fast` moves two.
- If the list has a loop, `fast` gets into the loop and catches up with `slow`, so they meet.
- If the list ends, `fast` reaches `nil`. Check `fast` and `fast.Next` before you move it two steps.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- This is Floyd's cycle detection, also called the tortoise and hare. It needs two pointers and no extra memory.
- Without a loop, `fast` reaches the end of the list first, and the loop stops.
- With a loop, `fast` enters it and gains one step on `slow` each round. The gap closes until they meet, so the pointers must be equal at some point.
- The check `fast.Next != nil` must come before `fast.Next.Next`, or moving two steps would dereference a `nil` pointer.

```go
func HasCycle(head *Node) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/13-has-cycle`.

</details>
