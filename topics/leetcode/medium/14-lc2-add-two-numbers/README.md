# 14 — Add two numbers stored as lists

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/14-lc2-add-two-numbers) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/14-lc2-add-two-numbers/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/14-lc2-add-two-numbers/leetcode_test.go)

## Task

In `leetcode.go`, the stub defines `ListNode`. Implement `AddTwoNumbers(l1, l2 *ListNode) *ListNode`. Each list holds the digits of a number in reverse order, so the ones digit comes first. Return a new list with the sum, in the same form.

- `[2 4 3] + [5 6 4]` is `[7 0 8]`, which is 342 + 465 = 807.
- The lists can have different lengths.
- A carry at the end adds a digit: `[1] + [9 9]` is `[0 0 1]`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/14-lc2-add-two-numbers
```

The tests fail until you implement the function.

## Hints

- Walk both lists together, adding the digits and the carry from the last step.
- Each step writes `sum % 10` and keeps `sum / 10` as the carry.
- Keep going while either list has digits, or while a carry is left over.
- A dummy head node makes appending the first digit the same as the rest.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Digits are stored least significant first, so a single pass from the head adds them in the right order, carrying as it goes.
- The loop condition covers three cases: digits left in `l1`, digits left in `l2`, and a carry left over. That is why `[1] + [9 9]` ends with an extra `1`.
- The dummy node saves a special case for the first digit. The answer starts at `dummy.Next`.

```go
func AddTwoNumbers(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	carry := 0
	for l1 != nil || l2 != nil || carry != 0 {
		sum := carry
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}
		carry = sum / 10
		tail.Next = &ListNode{Val: sum % 10}
		tail = tail.Next
	}
	return dummy.Next
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/14-lc2-add-two-numbers`.

</details>
