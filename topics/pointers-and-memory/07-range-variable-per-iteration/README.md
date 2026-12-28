# 07 — Taking the address of a loop variable

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/07-range-variable-per-iteration) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/07-range-variable-per-iteration/main.go)

## Question

```go
func main() {
	var ptrs []*int
	for i := range 3 {
		ptrs = append(ptrs, &i)
	}
	for _, p := range ptrs {
		fmt.Println(*p)
	}

	vals := []int{10, 20}
	var refs []*int
	for _, v := range vals {
		refs = append(refs, &v)
	}
	fmt.Println(*refs[0], *refs[1])
}
```

Predict the output. Before Go 1.22, every iteration reused one loop variable, so all the pointers were equal. What does Go 1.22 do?

Run it: `go run ./topics/pointers-and-memory/07-range-variable-per-iteration`

<details markdown="1">
<summary>Answer</summary>

```text
0
1
2
10 20
```

**Explanation**

- Since Go 1.22, each iteration of a `for` loop has its own copy of the loop variable. `&i` in each iteration points to a different variable.
- The three pointers therefore hold `0`, `1` and `2`. Before Go 1.22, all three would have pointed to one variable, and all would have printed `3`.
- The same rule covers `range` loops. `&v` gives a different pointer each time, so `refs` holds `10` and `20`.
- The change is backward-compatible for most code, but it still matters if you read an older tutorial or a module with `go 1.21` in its `go.mod`.

</details>
