# 19 — The first pointer that is not nil

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/19-first-non-nil) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/19-first-non-nil/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/19-first-non-nil/memory_test.go)

## Task

Optional settings are often passed as pointers, where `nil` means "not set". In `memory.go`, implement `FirstNonNil(ps ...*int) *int`. It returns the first pointer in `ps` that is not `nil`.

- Skip `nil` pointers.
- Return the pointer itself, not the value it points to, so a caller can compare it with `==`.
- With no pointers, or only `nil` pointers, return `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/19-first-non-nil
```

The tests fail until you implement the function.

## Hints

- `ps` is a slice of pointers, so `range` gives each pointer in turn.
- Compare a pointer with `nil` with `!=`, the same way you compare with any other value.
- Return as soon as you find one, so the later pointers are never looked at.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A pointer is compared with `nil` directly, with no dereference, so checking is safe even when the value behind it is unknown.
- Returning `p` gives back the same address the caller passed in. The test compares the pointers themselves.
- The variadic parameter `ps ...*int` takes any number of pointers, and an empty call gives an empty slice, which returns `nil`.

```go
func FirstNonNil(ps ...*int) *int {
	for _, p := range ps {
		if p != nil {
			return p
		}
	}
	return nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/19-first-non-nil`.

</details>
