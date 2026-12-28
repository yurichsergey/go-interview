# 10 — `append` on a sub-slice overwrites the parent

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/10-append-overwrites-parent) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/10-append-overwrites-parent/main.go)

## Question

```go
s := []int{1, 2, 3, 4, 5}
head := s[:2]

head = append(head, 100)
fmt.Println("head:", head)
fmt.Println("s:   ", s)

head = append(head, 200, 300, 400)
fmt.Println("head:", head)
fmt.Println("s:   ", s)
```

Predict all four lines. Which `append` writes into `s`, and which one does not?

Run it: `go run ./topics/slices/10-append-overwrites-parent`

<details markdown="1">
<summary>Answer</summary>

```text
head: [1 2 100]
s:    [1 2 100 4 5]
head: [1 2 100 200 300 400]
s:    [1 2 100 4 5]
```

**Explanation**

- `head` has `len 2` but `cap 5`, because it shares the array of `s`.
- The first `append` fits within `cap`, so it writes `100` into `s[2]`. That is the overwrite: `s` changes even though we only touched `head`.
- The second `append` needs `len 6`, which is more than `cap 5`. Go allocates a new array, so `s` is no longer affected.
- Rule of thumb: appending to a sub-slice can silently overwrite data after it. Use a full slice expression (exercise 11) when you need isolation.

</details>
