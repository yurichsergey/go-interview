# 08 — Struct padding and field order

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/08-struct-padding) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/08-struct-padding/main.go)

## Question

```go
type Bad struct {
	A bool
	B int64
	C bool
}

type Good struct {
	B int64
	A bool
	C bool
}

func main() {
	fmt.Println(unsafe.Sizeof(Bad{}), unsafe.Sizeof(Good{}))
	fmt.Println(unsafe.Alignof(int64(0)), unsafe.Offsetof(Bad{}.B))
}
```

Predict the two lines. `Bad` and `Good` have the same three fields in a different order. Why is one of them bigger? An `int64` must start at a multiple of 8 bytes. Where does `B` start in `Bad`?

Run it: `go run ./topics/pointers-and-memory/08-struct-padding`

<details markdown="1">
<summary>Answer</summary>

```text
24 16
8 8
```

**Explanation**

- In `Bad`, `A` sits at offset 0, then 7 bytes of padding come before `B`, because `B` needs an 8-byte boundary. `C` is at offset 16, and the struct is padded to 24 so that its size is a multiple of its alignment.
- In `Good`, `B` is first at offset 0, then `A` and `C` fit next to each other at offsets 8 and 9. The struct is 16 bytes.
- `unsafe.Alignof(int64(0))` is `8`, and `unsafe.Offsetof(Bad{}.B)` is `8`, which is where `B` starts.
- Order fields from largest to smallest to save memory. Use `unsafe.Sizeof` to check the result, and only for large structs that are copied or stored in bulk.

</details>
