# 06 — Arrays are copied when passed by value

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/06-array-value-vs-pointer) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/06-array-value-vs-pointer/main.go)

## Question

```go
func bump(a [3]int) {
	a[0]++
}

func bumpPtr(a *[3]int) {
	a[0]++
}

func main() {
	arr := [3]int{1, 2, 3}
	bump(arr)
	fmt.Println(arr[0])

	bumpPtr(&arr)
	fmt.Println(arr[0])

	p := &arr
	p[1] = 20
	fmt.Println(arr)
}
```

Predict the three lines. Unlike a slice, an array is a value. Which function changes the caller's array?

Run it: `go run ./topics/pointers-and-memory/06-array-value-vs-pointer`

<details markdown="1">
<summary>Answer</summary>

```text
1
2
[2 20 3]
```

**Explanation**

- Passing `arr` to `bump` copies all three elements, so the change to `a[0]` is lost when `bump` returns.
- `bumpPtr` takes `&arr`, so `a[0]++` changes the caller's array. The first element becomes `2`.
- `p[1] = 20` works through the pointer to an array, because Go dereferences automatically for indexing.
- A slice would behave differently. Passing a slice shares the array, so `bump` would have changed the caller's elements.

</details>
