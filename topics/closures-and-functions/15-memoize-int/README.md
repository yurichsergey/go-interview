# 15 — Memoize with a closure

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/15-memoize-int) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/15-memoize-int/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/15-memoize-int/closures_test.go)

## Task

In `closures.go`, implement `Memoize(f func(int) int) func(int) int`. It returns a function with the same results as `f`, but it calls `f` at most once for each argument.

- The first call with an argument calls `f` and saves the result.
- A later call with the same argument returns the saved result without calling `f`.
- A result of `0` must also be saved. The test checks that `f` runs once when it returns `0`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/15-memoize-int
```

The tests fail until you implement the function. The tests count how often `f` runs.

## Hints

- Create the cache inside `Memoize`, so the returned closure keeps it.
- A map that stores `int` values returns `0` for a missing key. You cannot tell "missing" from "stored `0`" with one lookup. Use the two-value form, `v, ok := cache[n]`, or keep a second map.
- The cache is created once and then shared by every call.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The cache is created in `Memoize`, so the closure keeps it between calls.
- The closure checks the cache before it calls `f`. A miss calls `f`, stores the result, and returns it.
- The `seen` map is needed because `0` is a valid result. A map lookup alone cannot tell a stored `0` from a missing key, so the code records that the key was seen.

```go
func Memoize(f func(int) int) func(int) int {
	cache := make(map[int]int)
	seen := make(map[int]bool)
	return func(n int) int {
		if seen[n] {
			return cache[n]
		}
		v := f(n)
		cache[n] = v
		seen[n] = true
		return v
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/15-memoize-int`.

</details>
