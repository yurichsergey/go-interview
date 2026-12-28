# 13 — Passing a slice to a function

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/13-pass-slice-to-function) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/13-pass-slice-to-function/main.go)

## Question

```go
func modify(s []int) {
	s[0] = 100
	s = append(s, 200)
	s[1] = 300
	fmt.Println("inside:", s)
}

func main() {
	nums := make([]int, 2, 2)
	nums[0], nums[1] = 1, 2

	modify(nums)
	fmt.Println("outside:", nums)
}
```

Predict both lines. Which changes made inside `modify` are visible in `main`?

Run it: `go run ./topics/slices/13-pass-slice-to-function`

<details markdown="1">
<summary>Answer</summary>

```text
inside: [100 300 200]
outside: [100 2]
```

**Explanation**

- A slice is passed **by value**: the function gets a copy of the header (pointer, `len`, `cap`), not a copy of the elements.
- `s[0] = 100` writes into the shared array, so `main` sees `100`.
- `append` is called on a slice with `len == cap == 2`, so it allocates a new array. The function's `s` now points at that new array.
- `s[1] = 300` writes to the **new** array. `main`'s `nums` still points at the old one, which keeps `2`.
- Rule: a function can modify existing elements of a caller's slice, but it cannot change the caller's `len`. To change length, return the new slice (`s = modify(s)`).

</details>
