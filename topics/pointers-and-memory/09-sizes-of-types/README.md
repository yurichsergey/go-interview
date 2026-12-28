# 09 — The size of common types

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/09-sizes-of-types) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/09-sizes-of-types/main.go)

## Question

```go
func main() {
	fmt.Println(unsafe.Sizeof(""), unsafe.Sizeof([]int{}), unsafe.Sizeof(map[int]int{}))

	var e any
	fmt.Println(unsafe.Sizeof(e), unsafe.Sizeof(new(int)))

	fmt.Println(unsafe.Sizeof(int32(0)), unsafe.Sizeof(struct{}{}))
}
```

Predict the three lines. Assume a 64-bit platform. A string is a pointer and a length, a slice is a pointer, a length and a capacity, and an interface is a type and a value. Which types are a single pointer?

Run it: `go run ./topics/pointers-and-memory/09-sizes-of-types`

<details markdown="1">
<summary>Answer</summary>

```text
16 24 8
16 8
4 0
```

**Explanation**

- A `string` header is a pointer and a length, which is 16 bytes on 64-bit. A slice header adds a capacity, so it is 24 bytes.
- A map is a pointer to the runtime structure, so `unsafe.Sizeof(map...)` is 8.
- An `any` value holds a type pointer and a data pointer, so it is 16 bytes. A `*int` is one pointer, 8 bytes.
- `int32` is 4 bytes, and an empty struct takes no space, so its size is 0.
- These sizes are the headers, not the data. A slice of a million ints is still 24 bytes on the stack, plus the array it points to.

</details>
