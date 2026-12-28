# 14 — Sort with sort.Interface

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/14-sort-by-age) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/14-sort-by-age/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/14-sort-by-age/interfaces_test.go)

## Task

`sort.Sort` works on any type that implements `sort.Interface`, which has three methods: `Len() int`, `Less(i, j int) bool` and `Swap(i, j int)`. In `interfaces.go`, implement:

- `ByAge.Len()`, `ByAge.Less(i, j)` and `ByAge.Swap(i, j)` — `Less` compares ages, so youngest comes first.
- `SortByAge(people []Person)` — sort `people` in place by calling `sort.Sort(ByAge(people))`.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/interfaces/14-sort-by-age
```

The tests fail until you implement the methods and the function.

## Hints

- `ByAge` is a slice type, so `len(a)` works in `Len`.
- `Swap` can use the parallel assignment `a[i], a[j] = a[j], a[i]`.
- If two people have the same age, `sort.Sort` may reorder them. Use `sort.Stable` if the original order must be kept.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `sort.Sort` does not know about `Person`. It only calls `Len`, `Less` and `Swap`, so the sorting algorithm and the data are kept apart. This is the same design as `sort.Slice`, which takes a `less` function instead.
- `ByAge` is a conversion of `[]Person`, so it shares the same backing array. `Swap` on `ByAge` therefore changes the caller's slice.
- `sort.Sort` is not stable. Use `sort.Stable(ByAge(people))` when equal ages must keep their order.

```go
func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

func SortByAge(people []Person) {
	sort.Sort(ByAge(people))
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/14-sort-by-age`.

</details>
