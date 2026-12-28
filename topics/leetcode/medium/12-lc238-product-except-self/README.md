# 12 — Product of array except self

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/12-lc238-product-except-self) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/12-lc238-product-except-self/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/12-lc238-product-except-self/leetcode_test.go)

## Task

In `leetcode.go`, implement `ProductExceptSelf(nums []int) []int`. `out[i]` is the product of every element of `nums` except `nums[i]`.

- `[1, 2, 3, 4]` gives `[24, 12, 8, 6]`.
- Do not use division. A zero in the input would break it.
- Run in O(n) time. The result slice does not count as extra space.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/12-lc238-product-except-self
```

The tests fail until you implement the function.

## Hints

- Each `out[i]` is the product of everything to its left, times everything to its right.
- Fill the result with the left products in one pass, keeping a running product.
- Then make a second pass from the right, multiplying each entry by a running product of the right side.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The left pass stores in `out[i]` the product of `nums[0..i-1]`. The right pass multiplies in the product of `nums[i+1..]`, using a running `suffix`.
- Both passes keep one running value, so no extra array is needed.
- Zeros need no special case, because a product of prefixes and suffixes never divides by them.

```go
func ProductExceptSelf(nums []int) []int {
	out := make([]int, len(nums))
	prefix := 1
	for i, n := range nums {
		out[i] = prefix
		prefix *= n
	}
	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/12-lc238-product-except-self`.

</details>
