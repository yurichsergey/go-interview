# 19 — Clone a struct that holds a slice

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/19-team-clone) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/19-team-clone/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/19-team-clone/structs_test.go)

## Task

Exercise 05 showed that copying a struct copies the slice header, not the array behind it. In `structs.go`, implement `(t Team) Clone() Team`, which returns a copy that is fully independent of `t`:

- `Name` is copied.
- `Members` gets a new array with the same elements, so changing an element of the copy, or appending to it, does not change `t`. Changing `t` later must not change the copy either.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/structs-and-methods/19-team-clone
```

The tests fail until you implement the method.

## Hints

- Assignment copies the struct, so inside `Clone` you can change `t.Members` and return `t`. The change only affects the copy.
- The standard library has `slices.Clone(s)`, which allocates a new array and copies the elements into it.
- Copying the struct first and then the slice is enough. You do not need to copy each `Name`, because strings are immutable.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Clone` has a value receiver, so `t` is already a copy of the struct. Setting `t.Members` changes only that copy.
- `slices.Clone` allocates a new backing array and copies the elements. After that, the copy and the original share nothing.
- A deep copy is needed for any reference inside the struct: slices, maps and pointers. Strings are immutable, so sharing them is safe.
- A struct that holds only values (numbers, strings, arrays) can be copied with plain assignment. The moment it holds a reference, check whether a copy must be deep.

```go
func (t Team) Clone() Team {
	t.Members = slices.Clone(t.Members)
	return t
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/19-team-clone`.

</details>
