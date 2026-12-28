# 20 — A pointer into a slice element

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/20-last-element-pointer) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/20-last-element-pointer/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/20-last-element-pointer/memory_test.go)

## Task

`&s[i]` gives a pointer to an element inside the slice's array, and writing through that pointer changes the slice. In `memory.go`, implement `LastPtr(s []int) *int`. It returns a pointer to the last element of `s`.

- Writing through the returned pointer changes `s`.
- For an empty slice, return `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/20-last-element-pointer
```

The tests fail until you implement the function.

## Hints

- The last index is `len(s) - 1`. Check for the empty case first, so you never index with `-1`.
- `&s[i]` takes the address of an element. It is not a copy.
- A pointer into an array keeps that array alive, which is how the garbage collector knows not to free it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `&s[len(s)-1]` is the address of the element inside the array. The pointer and the slice refer to the same memory.
- The empty check comes first, because `len(s)-1` would be `-1` and indexing with it panics.
- Holding a pointer into a slice keeps the whole backing array alive, even after the slice itself is gone. A small pointer can therefore hold a large array in memory. Copy the element out when you need only its value.

```go
func LastPtr(s []int) *int {
	if len(s) == 0 {
		return nil
	}
	return &s[len(s)-1]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/20-last-element-pointer`.

</details>
